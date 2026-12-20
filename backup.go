package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"jike-insight/internal/model"
)

const defaultBackupBytes int64 = 256 << 20
const maxBackupPosts = 100000

var errBackupPosts = errors.New("单次备份最多支持 100000 条记录")

// Use the same byte budget for a raw backup download and its subsequent upload.
// An explicit override is useful when moving a particularly large local archive.
func configuredBackupBytes() (int64, error) {
	value := os.Getenv("JIKE_BACKUP_MAX_MIB")
	if value == "" {
		return defaultBackupBytes, nil
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n < 1 || n > 4096 {
		return 0, errors.New("JIKE_BACKUP_MAX_MIB 须为 1 至 4096 之间的整数（MiB）")
	}
	return n << 20, nil
}

func (s *server) backupLimit() int64 {
	if s.backupBytes > 0 {
		return s.backupBytes
	}
	return defaultBackupBytes
}
func (s *server) backupTooLarge(w http.ResponseWriter) {
	fail(w, http.StatusRequestEntityTooLarge, fmt.Errorf("原始备份超过当前容量上限（%d 字节）；可在有足够内存的电脑上调高 JIKE_BACKUP_MAX_MIB 并重启后重试，当前档案未改变", s.backupLimit()))
}

// Decode one post at a time rather than buffering the complete JSON root in the
// decoder as well as in the Dataset. Nothing is persisted until EOF is verified.
func decodeBackup(r io.Reader, data *model.Dataset) error {
	d := json.NewDecoder(r)
	start, err := d.Token()
	if err != nil {
		return err
	}
	if start != json.Delim('{') {
		return errors.New("原始备份必须是 JSON 对象")
	}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		name, ok := key.(string)
		if !ok {
			return errors.New("无效的备份字段")
		}
		var target any
		switch strings.ToLower(name) {
		case "posts":
			if data.Posts != nil {
				return errors.New("posts 字段重复")
			}
			a, err := d.Token()
			if err != nil {
				return err
			}
			if a != json.Delim('[') {
				return errors.New("posts 必须是数组")
			}
			data.Posts = make([]model.Post, 0)
			for d.More() {
				if len(data.Posts) >= maxBackupPosts {
					return errBackupPosts
				}
				var p model.Post
				if err = d.Decode(&p); err != nil {
					return err
				}
				data.Posts = append(data.Posts, p)
			}
			if _, err = d.Token(); err != nil {
				return err
			}
			continue
		case "profile":
			target = &data.Profile
		case "syncedat":
			target = &data.SyncedAt
		case "source":
			target = &data.Source
		case "scanreachedend":
			target = &data.ScanReachedEnd
		case "schemaversion":
			target = &data.Schema
		default:
			var ignored json.RawMessage
			target = &ignored
		}
		if err = d.Decode(target); err != nil {
			return err
		}
	}
	if _, err = d.Token(); err != nil {
		return err
	}
	// Token, unlike More, rejects unmatched closing delimiters after the root.
	if _, err = d.Token(); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("备份末尾包含多余内容")
	}
	return nil
}

func (s *server) readBackup(w http.ResponseWriter, r *http.Request, data *model.Dataset) bool {
	limit := s.backupLimit()
	if r.ContentLength > limit {
		s.backupTooLarge(w)
		return false
	}
	// Also enforce the budget for chunked uploads, including trailing whitespace.
	body := http.MaxBytesReader(w, r.Body, limit)
	defer body.Close()
	if err := decodeBackup(body, data); err != nil {
		var large *http.MaxBytesError
		switch {
		case errors.As(err, &large):
			s.backupTooLarge(w)
		case errors.Is(err, errBackupPosts):
			fail(w, http.StatusBadRequest, err)
		default:
			fail(w, http.StatusBadRequest, fmt.Errorf("JSON 格式无效：%w", err))
		}
		return false
	}
	return true
}

// Check the exact encoded payload (including Encoder.Encode's final newline)
// before sending attachment headers; never return a truncated successful export.
func (s *server) writeBackup(w http.ResponseWriter, data model.Dataset) {
	if len(data.Posts) > maxBackupPosts {
		fail(w, http.StatusRequestEntityTooLarge, errBackupPosts)
		return
	}
	b, err := json.Marshal(data)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	if int64(len(b))+1 > s.backupLimit() {
		s.backupTooLarge(w)
		return
	}
	w.Header().Set("Content-Disposition", "attachment; filename=jike-archive-source.json")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(b)
	_, _ = io.WriteString(w, "\n")
}
