package main

import (
	"jike-insight/internal/model"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSkillCoverage(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, loc)
	for _, tc := range []struct {
		name    string
		year    int
		synced  time.Time
		end, ok bool
	}{
		{"current", 2026, now, true, true},
		{"unknown pagination", 2026, now, false, false},
		{"missing timestamp", 2026, time.Time{}, true, false},
		{"stale", 2026, now.AddDate(0, 0, -1), true, false},
		{"implicit latest", 0, now.AddDate(0, 0, -1), true, false},
		{"past year", 2025, now.AddDate(0, 0, -1), true, true},
		{"before year end", 2025, time.Date(2025, 12, 31, 15, 59, 59, 0, time.UTC), true, false},
		{"after year end", 2025, time.Date(2025, 12, 31, 16, 0, 0, 0, time.UTC), true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := checkCoverage(model.Dataset{SyncedAt: tc.synced, ScanReachedEnd: tc.end}, tc.year, now)
			if (err == nil) != tc.ok {
				t.Fatalf("unexpected coverage: %v", err)
			}
		})
	}
}

func TestSkillStopsBeforeOutput(t *testing.T) {
	for _, body := range []string{"", "broken", `{"posts":[]}`, `{"posts":[{}]}`, `{"posts":[{"id":"a","createdAt":"2024-01-01"}]}`, `{"posts":[{"id":"a","createdAt":"2025-01-01"}]}`} {
		dir := t.TempDir()
		file := filepath.Join(dir, "input.json")
		if body != "" {
			if err := os.WriteFile(file, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		out := filepath.Join(dir, "out")
		err := yearbookCommand([]string{"yearbook", "export", "--require-current", "--input", file, "--offline", "--year", "2025", "--out", out})
		if err == nil || !strings.HasPrefix(err.Error(), "REAUTH_REQUIRED:") {
			t.Fatalf("expected reauthorization: %v", err)
		}
		if _, e := os.Stat(out); !os.IsNotExist(e) {
			t.Fatal("unexpected output")
		}
	}
}
