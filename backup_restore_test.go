package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"jike-insight/internal/model"
	"jike-insight/internal/store"
)

// Exercise real HTTP, separate source/destination stores and a fresh server instance.
// Use synthetic Raw data so the backup really crosses the legacy 16 MiB boundary.
func TestLargeBackupHTTPRoundTrip(t *testing.T) {
	newStore := func(dir string) *store.Store {
		t.Helper()
		st, err := store.New(dir)
		if err != nil {
			t.Fatal(err)
		}
		return st
	}
	serve := func(st *store.Store) *httptest.Server {
		s := &server{store: st}
		m := http.NewServeMux()
		m.HandleFunc("GET /api/export", s.exportData)
		m.Handle("POST /api/import", sameOriginOnly(http.HandlerFunc(s.importData)))
		return httptest.NewServer(m)
	}
	src := newStore(t.TempDir())
	d := model.Dataset{Source: "import", Schema: 2, SyncedAt: time.Unix(1700000000, 0).UTC(), Profile: model.Profile{Username: "roundtrip-fixture"}}
	pad := strings.Repeat("x", 4096)
	for i := 0; i < 4600; i++ {
		d.Posts = append(d.Posts, model.Post{ID: fmt.Sprintf("fixture-%d", i), Content: "合成记录", Type: "ORIGINAL_POST", CreatedAt: "2025-03-01T12:00:00+08:00", Raw: map[string]any{"padding": pad}})
	}
	if err := src.SaveDataset(d); err != nil {
		t.Fatal(err)
	}
	source := serve(src)
	defer source.Close()
	export := func(ts *httptest.Server) []byte {
		t.Helper()
		r, e := ts.Client().Get(ts.URL + "/api/export")
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		if r.StatusCode != 200 {
			t.Fatal(r.Status)
		}
		b, e := io.ReadAll(r.Body)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	backup := export(source)
	if len(backup) <= 16<<20 {
		t.Fatal("fixture too small")
	}
	dir := t.TempDir()
	dst := serve(newStore(dir))
	defer dst.Close()
	resp, e := dst.Client().Post(dst.URL+"/api/import", "application/json", bytes.NewReader(backup))
	if e != nil {
		t.Fatal(e)
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("%d-byte backup restore: %s", len(backup), resp.Status)
	}
	dst.Close()
	reopened := newStore(dir)
	got, e := reopened.LoadDataset()
	if e != nil || len(got.Posts) != 4600 {
		t.Fatalf("restored records=%d err=%v", len(got.Posts), e)
	}
	again := serve(reopened)
	defer again.Close()
	if sha256.Sum256(backup) != sha256.Sum256(export(again)) {
		t.Fatal("backup changed across restart and re-export")
	}
	t.Logf("%d bytes, %d records, restart and SHA-256 verified", len(backup), len(got.Posts))
}

func TestBackupWireBudget(t *testing.T) {
	d := model.Dataset{Posts: []model.Post{{ID: "fixture"}}}
	s := server{}
	full := httptest.NewRecorder()
	s.writeBackup(full, d)
	if full.Code != 200 {
		t.Fatal(full.Code)
	}
	body := full.Body.Bytes()
	s.backupBytes = int64(len(body))
	at := httptest.NewRecorder()
	s.writeBackup(at, d)
	if at.Code != 200 {
		t.Fatal("exact-limit export failed")
	}
	for _, unknownLength := range []bool{false, true} {
		for _, extra := range []bool{false, true} {
			b := append([]byte(nil), body...)
			if extra {
				b = append(b, ' ')
			}
			r := httptest.NewRequest("POST", "/api/import", bytes.NewReader(b))
			if unknownLength {
				r.ContentLength = -1
			}
			var got model.Dataset
			w := httptest.NewRecorder()
			ok := s.readBackup(w, r, &got)
			if (!extra && (!ok || len(got.Posts) != 1)) || (extra && (ok || w.Code != 413)) {
				t.Fatalf("unknownLength=%v extra=%v ok=%v status=%d", unknownLength, extra, ok, w.Code)
			}
		}
	}
	s.backupBytes--
	over := httptest.NewRecorder()
	s.writeBackup(over, d)
	if over.Code != 413 || over.Header().Get("Content-Disposition") != "" {
		t.Fatalf("oversized download status=%d attachment=%s", over.Code, over.Header().Get("Content-Disposition"))
	}
}

func TestConfiguredBackupBytes(t *testing.T) {
	for _, tc := range []struct {
		v    string
		want int64
	}{{"", 256 << 20}, {"1", 1 << 20}, {"512", 512 << 20}, {"0", 0}, {"4097", 0}, {"n/a", 0}} {
		t.Setenv("JIKE_BACKUP_MAX_MIB", tc.v)
		got, err := configuredBackupBytes()
		if got != tc.want || (err != nil) != (tc.want == 0) {
			t.Fatalf("%q: limit=%d err=%v", tc.v, got, err)
		}
	}
}

func TestBrokenBackupPreservesExistingFile(t *testing.T) {
	st, e := store.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = st.SaveDataset(model.Dataset{Posts: []model.Post{{ID: "original"}}}); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(st.Dir, "dataset.json")
	old, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	for _, body := range []string{`{"posts":[{"id":"cut"}`, `{"posts":[{"id":"unused"}]} {}`, `{"posts":[{"id":"unused"}]} ]`} {
		s := server{store: st}
		w := httptest.NewRecorder()
		s.importData(w, httptest.NewRequest("POST", "/api/import", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", w.Code)
		}
		after, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(old, after) {
			t.Fatalf("invalid upload changed stored dataset: %v", e)
		}
	}
}
