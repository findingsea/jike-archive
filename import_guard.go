package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"jike-insight/internal/analytics"
	"jike-insight/internal/model"
	"jike-insight/internal/yearbook"
)

// A preview retains no archive contents. Its single-use receipt is bound to the
// exact upload bytes; writes, deletion, restart and expiry invalidate it.
type importPreview struct {
	receipt string
	digest  string
	expires time.Time
}

func validateImport(data model.Dataset) error {
	if len(data.Posts) == 0 {
		return errors.New("请选择含有非空 posts 数组的原始备份，不支持聚合档案 JSON")
	}
	for i, p := range data.Posts {
		if strings.TrimSpace(p.ID) == "" {
			return fmt.Errorf("第 %d 条记录缺少动态 ID，整份备份未导入", i+1)
		}
		if _, ok := yearbook.ParseTime(p.CreatedAt, time.UTC); !ok {
			return fmt.Errorf("第 %d 条记录缺少有效发布时间，整份备份未导入", i+1)
		}
	}
	return nil
}

func (s *server) importData(w http.ResponseWriter, r *http.Request) {
	epoch := s.epoch.Load()
	var data model.Dataset
	h := sha256.New()
	original := r.Body
	defer original.Close()
	r.Body = io.NopCloser(io.TeeReader(original, h))
	if !s.readBackup(w, r, &data) {
		return
	}
	if err := validateImport(data); err != nil {
		fail(w, 400, err)
		return
	}
	digest := hex.EncodeToString(h.Sum(nil))
	s.mu.Lock()
	if s.epoch.Load() != epoch {
		s.mu.Unlock()
		fail(w, 409, errors.New("档案状态已改变，请重新预览"))
		return
	}
	current, err := s.store.LoadDataset()
	exists := err == nil
	if !exists && !errors.Is(err, os.ErrNotExist) {
		s.mu.Unlock()
		fail(w, 500, errors.New("无法读取原档案，未执行替换"))
		return
	}
	if r.URL.Query().Get("preview") == "1" {
		var nonce [24]byte
		if _, err := rand.Read(nonce[:]); err != nil {
			s.mu.Unlock()
			fail(w, 500, err)
			return
		}
		receipt := hex.EncodeToString(nonce[:])
		s.pending = importPreview{receipt, digest, time.Now().Add(10 * time.Minute)}
		s.mu.Unlock()
		writeJSON(w, 200, map[string]any{"receipt": receipt, "records": len(data.Posts), "existingRecords": len(current.Posts), "replaces": exists})
		return
	}
	receipt := r.Header.Get("X-Import-Confirmation")
	if (exists || receipt != "") && (receipt == "" || receipt != s.pending.receipt || digest != s.pending.digest || !time.Now().Before(s.pending.expires)) {
		s.mu.Unlock()
		fail(w, 409, errors.New("请先预览并确认本次导入；原档案未改变"))
		return
	}
	data.Source = "import"
	data.ScanReachedEnd = false
	data.Schema = 2
	if data.SyncedAt.IsZero() {
		data.SyncedAt = time.Now()
	}
	err = s.store.SaveImportedDataset(data)
	if err == nil {
		s.pending = importPreview{}
		s.epoch.Add(1)
	}
	s.mu.Unlock()
	if err != nil {
		fail(w, 500, fmt.Errorf("未能保存还原副本或新档案：%w", err))
		return
	}
	writeJSON(w, 200, analytics.Build(data))
}

func (s *server) previousBackup(w http.ResponseWriter, r *http.Request) {
	data, err := s.store.LoadPreviousDataset()
	if errors.Is(err, os.ErrNotExist) {
		fail(w, 404, errors.New("没有上次导入前的备份"))
		return
	}
	if err != nil {
		fail(w, 500, err)
		return
	}
	s.writeBackup(w, data)
}
