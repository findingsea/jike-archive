package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"jike-insight/internal/model"
)

// Replace only the upstream transport. Requests to the application still use
// production HTTP routes and independent temporary data directories.
func mockArchivePages(t *testing.T, first, last string) {
	t.Helper()
	old := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = old })
	http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Path {
		case "/1.0/users/profile":
			body = `{"user":{"username":"sync-fixture","screenName":"合成用户"}}`
		case "/1.0/personalUpdate/single":
			var page struct{ LoadMoreKey string }
			if err := json.NewDecoder(r.Body).Decode(&page); err != nil {
				return nil, err
			}
			switch page.LoadMoreKey {
			case "":
				body = first
			case "next":
				body = last
			default:
				return nil, fmt.Errorf("unexpected fixture cursor")
			}
		default:
			return nil, fmt.Errorf("unexpected upstream route: %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})
}

const syncInput = `{"username":"sync-fixture","maxPages":2}`

func connectFixture(t *testing.T, a *privacyApp) {
	t.Helper()
	if err := a.store.SaveTokens(model.TokenPair{AccessToken: "fixture-only"}); err != nil {
		t.Fatal(err)
	}
}

func TestArchiveRecordLimit(t *testing.T) {
	posts := make([]model.Post, maxBackupPosts+1)
	for i := range posts {
		posts[i] = model.Post{ID: fmt.Sprint(i), CreatedAt: "2024-02-29T00:00:00Z"}
	}
	if err := validateArchivePosts(posts[:maxBackupPosts]); err != nil {
		t.Fatal("at limit:", err)
	}
	if err := validateArchivePosts(posts); err != errBackupPosts {
		t.Fatal("over limit:", err)
	}
}

func TestSyncAndImportRejectSameRecords(t *testing.T) {
	for _, tc := range []struct{ name, rows, detail string }{
		{"null", `[null]`, "第 1 条"},
		{"empty_object", `[{}]`, "动态 ID"},
		{"whitespace_id", `[{"id":"  ","createdAt":"2024-02-29"}]`, "动态 ID"},
		{"missing_time", `[{"id":"id"}]`, "发布时间"},
		{"invalid_time", `[{"id":"id","createdAt":"2025-02-29"}]`, "发布时间"},
		{"mixed", `[{"id":"valid","createdAt":"2024-02-29"},{"id":"invalid","createdAt":"not-a-date"}]`, "第 2 条"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := newPrivacyApp(t)
			connectFixture(t, a)
			a.call("POST", "/api/import", fixtureBackup("previous"), nil, 200)
			current := fixtureBackup("current")
			a.call("POST", "/api/import", current, a.preview(current), 200)
			before := fixtureHashes(t, a.store.Dir)
			mockArchivePages(t, `{"data":`+tc.rows+`}`, "")
			for _, path := range []string{"/api/import?preview=1", "/api/import"} {
				b := a.call("POST", path, `{"posts":`+tc.rows+`}`, nil, 400)
				if !strings.Contains(string(b), tc.detail) {
					t.Fatalf("%s omitted field or row number: %s", path, b)
				}
			}
			b := a.call("POST", "/api/sync", syncInput, nil, 502)
			if !strings.Contains(string(b), tc.detail) {
				t.Fatalf("sync omitted field or row number: %s", b)
			}
			if !reflect.DeepEqual(before, fixtureHashes(t, a.store.Dir)) {
				t.Fatal("rejected input changed dataset, previous backup or credentials")
			}
		})
	}
}

func TestSyncEmptyDoesNotCreateArchive(t *testing.T) {
	a := newPrivacyApp(t)
	connectFixture(t, a)
	before := fixtureHashes(t, a.store.Dir)
	mockArchivePages(t, `{"data":[]}`, "")
	a.call("POST", "/api/sync", syncInput, nil, 409)
	if !reflect.DeepEqual(before, fixtureHashes(t, a.store.Dir)) {
		t.Fatal("empty first sync persisted data")
	}
}

func TestSyncInvalidLastPageEndsStreamBeforeSave(t *testing.T) {
	a := newPrivacyApp(t)
	connectFixture(t, a)
	a.call("POST", "/api/import", fixtureBackup("original"), nil, 200)
	before := fixtureHashes(t, a.store.Dir)
	mockArchivePages(t, `{"data":[{"id":"ok","createdAt":"2025-02-28"}],"loadMoreKey":"next"}`, `{"data":[{"id":"bad"}]}`)
	b := a.call("POST", "/api/sync", syncInput, map[string]string{"Accept": ndjson}, 200)
	var stage string
	for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
		var e struct {
			Stage, Error string
			Status       int
		}
		if err := json.Unmarshal(line, &e); err != nil {
			t.Fatal(err)
		}
		stage = e.Stage
		switch stage {
		case "analyze", "save", "done":
			t.Fatalf("invalid input reached %s", stage)
		case "error":
			if e.Status != 502 || !strings.Contains(e.Error, "第 2 条") {
				t.Fatalf("unexpected terminal error: %+v", e)
			}
		}
	}
	if stage != "error" || !reflect.DeepEqual(before, fixtureHashes(t, a.store.Dir)) {
		t.Fatal("stream did not fail cleanly before any writes")
	}
}

func TestSyncedBackupRestoresInFreshStore(t *testing.T) {
	src, dst := newPrivacyApp(t), newPrivacyApp(t)
	connectFixture(t, src)
	mockArchivePages(t, `{"data":[{"id":"image-only","createdAt":"2024-02-29T22:15:00+08:00","pictures":[{"picUrl":"fixture"}]}],"loadMoreKey":"next"}`, `{"data":[{"id":"date-only","createdAt":"2025-03-01","content":"合成记录","extraField":"preserve"},{"id":"local-time","createdAt":"2025-03-01 09:15:30"}]}`)
	src.call("POST", "/api/sync", syncInput, nil, 200)
	backup := src.call("GET", "/api/export", "", nil, 200)
	dst.call("POST", "/api/import", string(backup), nil, 200)
	var synced, restored model.Dataset
	if e := json.Unmarshal(backup, &synced); e != nil {
		t.Fatal(e)
	}
	if e := json.Unmarshal(dst.call("GET", "/api/export", "", nil, 200), &restored); e != nil {
		t.Fatal(e)
	}
	if len(synced.Posts) != 3 || !synced.ScanReachedEnd || synced.Source != "jike_private_api" || synced.Posts[1].Raw["extraField"] != "preserve" {
		t.Fatal("incomplete source fixture")
	}
	// Import deliberately changes provenance and clears the platform scan flag.
	if restored.Source != "import" || restored.ScanReachedEnd {
		t.Fatal("incorrect restore provenance")
	}
	synced.Source = "import"
	synced.ScanReachedEnd = false
	if !reflect.DeepEqual(synced, restored) {
		t.Fatal("synced backup lost data on restore")
	}
}
