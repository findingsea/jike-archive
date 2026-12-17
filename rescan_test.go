package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"jike-insight/internal/model"
	"jike-insight/internal/store"
)

type rescanTransport func(*http.Request) (*http.Response, error)

func (f rescanTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRescanReplacesOnlyWithCompleteResult(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SaveTokens(model.TokenPair{AccessToken: "fixture"}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveDataset(model.Dataset{Posts: []model.Post{{ID: "old"}}}); err != nil {
		t.Fatal(err)
	}
	s := server{store: st}
	original := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = original })
	for _, tc := range []struct {
		page string
		code int
		id   string
	}{
		{`{"data":[{"id":"partial"}],"loadMoreKey":"next"}`, 409, "old"},
		{`not JSON`, 502, "old"},
		{`{"data":[]}`, 409, "old"},
		{`{"data":[{"id":"complete"}]}`, 502, "old"},
		{`{"data":[{"id":"complete","createdAt":"2025-03-01"}]}`, 200, "complete"},
	} {
		http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
			var body string
			switch r.URL.Path {
			case "/1.0/users/profile":
				body = `{"user":{"username":"fixture"}}`
			case "/1.0/personalUpdate/single":
				body = tc.page
			default:
				t.Fatalf("unexpected path: %s", r.URL.Path)
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
		})
		w := httptest.NewRecorder()
		s.syncArchive(w, httptest.NewRequest("POST", "/api/sync", strings.NewReader(`{"username":"fixture","maxPages":1}`)))
		d, err := st.LoadDataset()
		if err != nil || w.Code != tc.code || len(d.Posts) != 1 || d.Posts[0].ID != tc.id {
			t.Fatalf("status=%d dataset=%+v err=%v", w.Code, d, err)
		}
	}
}

func TestStreamSyncPages(t *testing.T) {
	for _, success := range []bool{true, false} {
		t.Run(fmt.Sprintf("success_%v", success), func(t *testing.T) {
			st, err := store.New(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if err := st.SaveTokens(model.TokenPair{AccessToken: "fixture"}); err != nil {
				t.Fatal(err)
			}
			if err := st.SaveDataset(model.Dataset{Posts: []model.Post{{ID: "old"}}}); err != nil {
				t.Fatal(err)
			}
			s := server{store: st}
			releasePage := make(chan struct{})
			defer func() {
				select {
				case <-releasePage:
				default:
					close(releasePage)
				}
			}()
			previous := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = previous })
			http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
				body := `{"user":{"username":"fixture"}}`
				code := 200
				if r.URL.Path == "/1.0/personalUpdate/single" {
					var req struct{ LoadMoreKey string }
					if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
						return nil, err
					}
					switch req.LoadMoreKey {
					case "":
						body = `{"data":[{"id":"a","createdAt":"2025-03-01"},{"id":"b","createdAt":"2025-03-02"}],"loadMoreKey":"second"}`
					case "second":
						select {
						case <-releasePage:
						case <-r.Context().Done():
							return nil, r.Context().Err()
						}
						if success {
							body = `{"data":[{"id":"c","createdAt":"2025-03-03"}]}`
						} else {
							code = 502
							body = "upstream unavailable"
						}
					default:
						return nil, fmt.Errorf("unexpected cursor: %q", req.LoadMoreKey)
					}
				} else if r.URL.Path != "/1.0/users/profile" {
					return nil, fmt.Errorf("unexpected upstream path: %q", r.URL.Path)
				}
				return &http.Response{StatusCode: code, Status: http.StatusText(code), Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
			})
			ts := httptest.NewServer(http.HandlerFunc(s.syncArchive))
			defer ts.Close()
			req, err := http.NewRequest("POST", ts.URL, strings.NewReader(`{"username":"fixture","maxPages":2}`))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Accept", ndjson)
			consumer := ts.Client()
			consumer.Timeout = 5 * time.Second
			resp, err := consumer.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != 200 || !strings.HasPrefix(resp.Header.Get("Content-Type"), ndjson) {
				t.Fatalf("unexpected %s %v", resp.Status, resp.Header)
			}
			scanner := bufio.NewScanner(resp.Body)
			type event struct {
				Stage                  string
				Pages, Records, Status int
				Archive                *model.Archive
				Error                  string
			}
			var got []event
			for scanner.Scan() {
				var e event
				if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
					t.Fatal(err)
				}
				got = append(got, e)
				// Page two cannot complete until page one's flushed line has reached a real HTTP client.
				if e.Stage == "scan" && e.Pages == 1 {
					close(releasePage)
				}
			}
			if err := scanner.Err(); err != nil {
				t.Fatal(err)
			}
			want := []event{{Stage: "profile"}, {Stage: "scan"}, {Stage: "scan", Pages: 1, Records: 2}}
			if success {
				want = append(want, event{Stage: "scan", Pages: 2, Records: 3}, event{Stage: "analyze", Pages: 2, Records: 3}, event{Stage: "save", Pages: 2, Records: 3}, event{Stage: "done", Pages: 2, Records: 3})
			} else {
				want = append(want, event{Stage: "error", Status: 502})
			}
			if len(got) != len(want) {
				t.Fatalf("events: %+v", got)
			}
			for i, e := range got {
				w := want[i]
				if e.Stage != w.Stage || e.Pages != w.Pages || e.Records != w.Records || e.Status != w.Status {
					t.Fatalf("event %d: got %+v want %+v", i, e, w)
				}
			}
			d, err := st.LoadDataset()
			if err != nil {
				t.Fatal(err)
			}
			last := got[len(got)-1]
			if success {
				if last.Archive == nil || last.Archive.PostCount != 3 || len(d.Posts) != 3 {
					t.Fatal("missing complete result")
				}
			} else if last.Error == "" || len(d.Posts) != 1 || d.Posts[0].ID != "old" {
				t.Fatal("failed scan replaced existing dataset or omitted error")
			}
		})
	}
}
