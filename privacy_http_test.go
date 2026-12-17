package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"jike-insight/internal/model"
	"jike-insight/internal/store"
)

// Exercise production routes using loopback HTTP, a fresh directory per case,
// and a transport that never contacts Jike. All identities are synthetic.
type privacyApp struct {
	*server
	http *httptest.Server
	t    *testing.T
}

func newPrivacyApp(t *testing.T) *privacyApp {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &server{store: st, sessions: map[string]time.Time{}}
	ts := httptest.NewServer(s.routes())
	t.Cleanup(ts.Close)
	ts.Client().Timeout = 6 * time.Second
	return &privacyApp{s, ts, t}
}
func (a *privacyApp) call(method, path, body string, headers map[string]string, want int) []byte {
	a.t.Helper()
	req, err := http.NewRequest(method, a.http.URL+path, strings.NewReader(body))
	if err != nil {
		a.t.Fatal(err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := a.http.Client().Do(req)
	if err != nil {
		a.t.Fatal(err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil || res.StatusCode != want {
		a.t.Fatalf("%s %s: status %d, expected %d, error %v", method, path, res.StatusCode, want, err)
	}
	return b
}
func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func fixtureBackup(id string) string {
	return fmt.Sprintf(`{"posts":[{"id":%q,"createdAt":"2025-03-01","content":""}]}`, id)
}
func (a *privacyApp) preview(b string) map[string]string {
	a.t.Helper()
	var p struct {
		Receipt         string
		Records         int
		ExistingRecords int
		Replaces        bool
	}
	err := json.Unmarshal(a.call("POST", "/api/import?preview=1", b, nil, 200), &p)
	if err != nil || p.Receipt == "" || p.Records != 1 || p.ExistingRecords != 1 || !p.Replaces {
		a.t.Fatalf("missing preview: %+v, %v", p, err)
	}
	return map[string]string{"X-Import-Confirmation": p.Receipt}
}

func TestProtectedImportHTTP(t *testing.T) {
	a := newPrivacyApp(t)
	old, newer := fixtureBackup("old-synthetic"), fixtureBackup("next-synthetic")
	a.call("POST", "/api/import", old, nil, 200)
	path := filepath.Join(a.store.Dir, "dataset.json")
	before := readFixture(t, path)
	for _, bad := range []string{`{"posts":[{}]}`, `{"posts":[null]}`, `{"posts":[{"id":"ok","createdAt":"2025-03-01"},{}]}`, `{"posts":[{"id":"   ","createdAt":"2025-03-01"}]}`, `{"posts":[{"id":"id","createdAt":"2025-02-30"}]}`} {
		for _, q := range []string{"", "?preview=1"} {
			a.call("POST", "/api/import"+q, bad, nil, 400)
		}
	}
	a.call("POST", "/api/import", newer, nil, 409)
	h := a.preview(newer)
	a.call("POST", "/api/import", fixtureBackup("substituted"), h, 409)
	if !bytes.Equal(before, readFixture(t, path)) || a.store.HasPreviousBackup() {
		t.Fatal("preview, cancellation or rejected input changed archive/backup")
	}
	a.call("POST", "/api/import", newer, h, 200)
	if !bytes.Equal(before, readFixture(t, filepath.Join(a.store.Dir, "dataset.previous.json"))) {
		t.Fatal("previous file not preserved byte-for-byte")
	}
	a.call("POST", "/api/import", newer, h, 409)
	// Download previous version on a new instance and actually restore it.
	ts := httptest.NewServer((&server{store: a.store}).routes())
	defer ts.Close()
	restart := &privacyApp{a.server, ts, t}
	previous := string(restart.call("GET", "/api/import/previous", "", nil, 200))
	restart.call("POST", "/api/import", previous, restart.preview(previous), 200)
	d, e := a.store.LoadDataset()
	if e != nil || d.Posts[0].ID != "old-synthetic" {
		t.Fatal("recovery failed")
	}
	h = restart.preview(newer)
	restart.call("DELETE", "/api/data", "", nil, 200)
	restart.call("POST", "/api/import", newer, h, 409)
	restart.call("GET", "/api/import/previous", "", nil, 404)
	if a.store.HasDataset() {
		t.Fatal("stale preview resurrected dataset")
	}
}
func TestRollbackCopyFailurePreservesLiveFile(t *testing.T) {
	a := newPrivacyApp(t)
	a.call("POST", "/api/import", fixtureBackup("old"), nil, 200)
	b := fixtureBackup("new")
	h := a.preview(b)
	path := filepath.Join(a.store.Dir, "dataset.json")
	before := readFixture(t, path)
	if err := os.Mkdir(filepath.Join(a.store.Dir, "dataset.previous.json"), 0700); err != nil {
		t.Fatal(err)
	}
	a.call("POST", "/api/import", b, h, 500)
	if !bytes.Equal(before, readFixture(t, path)) {
		t.Fatal("backup write failure replaced old file")
	}
}
func TestPublicSummaryOnWire(t *testing.T) {
	a := newPrivacyApp(t)
	a.call("POST", "/api/import", fixtureBackup("fixture"), nil, 200)
	for _, summary := range []bool{true, false} {
		for _, hide := range []bool{true, false} {
			pub := fmt.Sprintf(`{"visibility":"link","visibleSections":{"summary":%t},"hideExactNumbers":%t}`, summary, hide)
			a.call("PUT", "/api/publication", pub, nil, 200)
			var raw map[string]any
			if err := json.Unmarshal(a.call("GET", "/api/public/archive", "", nil, 200), &raw); err != nil {
				t.Fatal(err)
			}
			for _, k := range []string{"postCount", "activeDays", "yearsActive"} {
				v, ok := raw[k]
				if ok != (summary && !hide) || (ok && v != float64(1)) {
					t.Fatalf("summary=%v hide=%v field %s = %v", summary, hide, k, v)
				}
			}
		}
	}
	// Upgrade an existing on-disk snapshot without re-publishing or rebuilding from private data.
	snap, e := a.store.LoadSnapshot()
	if e != nil {
		t.Fatal(e)
	}
	snap.PostCount = 123
	snap.ActiveDays = 42
	snap.YearsActive = 5
	if e = a.store.SaveSnapshot(snap); e != nil {
		t.Fatal(e)
	}
	b := a.call("GET", "/api/public/archive", "", nil, 200)
	for _, k := range []string{"postCount", "activeDays", "yearsActive"} {
		if bytes.Contains(b, []byte(k)) {
			t.Fatalf("legacy snapshot retained %s", k)
		}
	}
	a.call("DELETE", "/api/publication", "", nil, 200)
	a.call("GET", "/api/public/archive", "", nil, 404)
}
func fixtureHashes(t *testing.T, dir string) map[string][32]byte {
	t.Helper()
	files, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	m := map[string][32]byte{}
	for _, f := range files {
		m[f.Name()] = sha256.Sum256(readFixture(t, filepath.Join(dir, f.Name())))
	}
	return m
}
func TestDemoIsolationHTTP(t *testing.T) {
	a := newPrivacyApp(t)
	const marker = "PRIVATE-SYNTHETIC"
	a.call("POST", "/api/import", fixtureBackup(marker), nil, 200)
	a.call("PUT", "/api/publication", `{"visibility":"link","displayName":"PRIVATE-SYNTHETIC"}`, nil, 200)
	if e := a.store.SaveTokens(model.TokenPair{AccessToken: marker}); e != nil {
		t.Fatal(e)
	}
	before := fixtureHashes(t, a.store.Dir)
	for _, path := range []string{"archive", "demo", "export", "export?format=archive", "annual", "status", "publication"} {
		b := a.call("GET", "/demo/api/"+path, "", nil, 200)
		if bytes.Contains(b, []byte(marker)) {
			t.Fatal("private fixture returned by demo " + path)
		}
		if strings.HasPrefix(path, "export") {
			var d struct{ Source string }
			if json.Unmarshal(b, &d) != nil || d.Source != "demo" {
				t.Fatal("export was not from demo")
			}
		}
	}
	for _, p := range []struct{ method, path string }{{"POST", "sync"}, {"POST", "import"}, {"POST", "import?preview=1"}, {"GET", "import/previous"}, {"PUT", "publication"}, {"DELETE", "publication"}, {"GET", "public/archive"}, {"DELETE", "data"}, {"POST", "logout"}, {"GET", "me"}, {"GET", "auth/poll"}, {"POST", "auth/start"}, {"GET", "future-endpoint"}} {
		a.call(p.method, "/demo/api/"+p.path, "", nil, 403)
	}
	h := map[string]string{"Referer": a.http.URL + "/demo/"}
	a.call("GET", "/api/export", "", h, 403)
	a.call("GET", "/api/public/archive", "", h, 403)
	a.call("DELETE", "/api/data", "", h, 403)
	if !reflect.DeepEqual(before, fixtureHashes(t, a.store.Dir)) {
		t.Fatal("demo requests changed live store")
	}
	a.call("GET", "/api/export", "", nil, 200)
}

func TestClearingRejectsInflightWrites(t *testing.T) {
	for _, action := range []string{"me", "sync", "auth/start", "auth/poll"} {
		for _, reset := range []string{"logout", "data"} {
			t.Run(action+"/"+reset, func(t *testing.T) {
				a := newPrivacyApp(t)
				a.call("POST", "/api/import", fixtureBackup("before"), nil, 200)
				if err := a.store.SaveTokens(model.TokenPair{AccessToken: "fixture-old", RefreshToken: "fixture-refresh"}); err != nil {
					t.Fatal(err)
				}
				a.sessions["fixture-session"] = time.Now().Add(time.Minute)
				blocked, release := make(chan struct{}), make(chan struct{})
				var once sync.Once
				resume := func() { once.Do(func() { close(release) }) }
				defer resume()
				transport := http.DefaultTransport
				t.Cleanup(func() { http.DefaultTransport = transport })
				http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
					b := "{}"
					code := 200
					h := http.Header{}
					wait := false
					switch r.URL.Path {
					case "/sessions.create":
						b = `{"uuid":"fixture-new"}`
						wait = true
					case "/sessions.wait_for_confirmation":
						b = `{"access_token":"fixture-poll","refresh_token":"fixture-r"}`
					case "/app_auth_tokens.refresh":
						h.Set("x-jike-access-token", "fixture-new")
						wait = action == "auth/poll"
					case "/1.0/users/profile":
						b = `{"user":{"username":"fixture"}}`
						if action == "me" {
							if r.Header.Get("x-jike-access-token") == "fixture-old" {
								code = 401
							} else {
								wait = true
							}
						}
					case "/1.0/personalUpdate/single":
						b = `{"data":[{"id":"new","createdAt":"2025-01-01"}]}`
						wait = true
					default:
						return nil, fmt.Errorf("unexpected upstream %s", r.URL.Path)
					}
					if wait {
						close(blocked)
						select {
						case <-release:
						case <-r.Context().Done():
							return nil, r.Context().Err()
						}
					}
					return &http.Response{StatusCode: code, Header: h, Body: io.NopCloser(strings.NewReader(b))}, nil
				})
				method, path, body := "GET", "/api/"+action, ""
				if action == "auth/poll" {
					path += "?session=fixture-session"
				}
				if action == "sync" || action == "auth/start" {
					method = "POST"
					body = `{"username":"fixture"}`
				}
				req, e := http.NewRequest(method, a.http.URL+path, strings.NewReader(body))
				if e != nil {
					t.Fatal(e)
				}
				done := make(chan int, 1)
				go func() {
					resp, e := a.http.Client().Do(req)
					if e != nil {
						done <- 0
						return
					}
					resp.Body.Close()
					done <- resp.StatusCode
				}()
				select {
				case <-blocked:
				case <-time.After(4 * time.Second):
					t.Fatal("upstream did not reach barrier")
				}
				m := "POST"
				if reset == "data" {
					m = "DELETE"
				}
				a.call(m, "/api/"+reset, "", nil, 200)
				resume()
				if code := <-done; code != 409 {
					t.Fatalf("stale request status %d", code)
				}
				if a.store.HasTokens() {
					t.Fatal("credentials resurrected")
				}
				a.call("GET", "/api/auth/poll?session=fixture-session", "", nil, 410)
				if a.store.HasDataset() != (reset == "logout") {
					t.Fatal("dataset changed after reset")
				}
				if reset == "logout" {
					d, e := a.store.LoadDataset()
					if e != nil || d.Posts[0].ID != "before" {
						t.Fatal("stale sync replaced dataset")
					}
				}
			})
		}
	}
}
