package main

import (
	"context"
	"encoding/json"
	"io"
	"jike-insight/internal/jike"
	"jike-insight/internal/model"
	"jike-insight/internal/store"
	yb "jike-insight/internal/yearbook"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInteractionCache(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := server{store: st}
	d := model.Dataset{Source: "jike_private_api", SyncedAt: time.Now(), Profile: model.Profile{Username: "self"}, Posts: []model.Post{
		{ID: "one", CreatedAt: "2026-02-01", Type: "ORIGINAL_POST", LikeCount: 2, CommentCount: 3},
		{ID: "two", CreatedAt: "2025-02-01", Type: "ORIGINAL_POST", LikeCount: 7}}}
	if err = st.SaveDataset(d); err != nil {
		t.Fatal(err)
	}
	if err = st.SaveTokens(model.TokenPair{AccessToken: "fixture"}); err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Path {
		case "/1.0/users/profile":
			body = `{"user":{"username":"self"}}`
		case "/1.0/originalPosts/listLikedUsers":
			var in map[string]any
			if json.NewDecoder(r.Body).Decode(&in) != nil || in["id"] != "one" {
				t.Fatal("wrong year")
			}
			if in["loadMoreKey"] == nil {
				body = `{"data":[{"username":"u1","screenName":"甲"}],"loadMoreKey":"next"}`
			} else {
				body = `{"data":[{"username":"u1","screenName":"甲"},{"username":"u2","screenName":"乙"}]}`
			}
		case "/1.0/comments/listPrimary":
			body = `{"data":[{"id":"a","user":{"username":"self","screenName":"我"},"replyCount":2,"hotReplies":[{"id":"b","user":{"username":"u2","screenName":"乙"}}]}]}`
		case "/1.0/comments/list":
			body = `{"data":[{"id":"b","user":{"username":"u2","screenName":"乙"}},{"id":"c","user":{"username":"u2","screenName":"乙"}}]}`
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	w := httptest.NewRecorder()
	s.routes().ServeHTTP(w, httptest.NewRequest("POST", "/api/annual/interactions?year=2026", nil))
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	b := yb.Build(d, 2026, time.Local)
	applyRanking(st, d, &b, time.Local)
	if b.Coverage.Likes != 2 || b.Coverage.Comments != 3 || len(b.Partners) != 2 || b.Partners[0].Name != "乙" || b.Partners[0].Score != 1+2*yb.CommentWeight {
		t.Fatalf("%+v %+v", b.Partners, b.Coverage)
	}
	d.SyncedAt = d.SyncedAt.Add(time.Minute)
	b = yb.Build(d, 2026, time.Local)
	applyRanking(st, d, &b, time.Local)
	if len(b.Partners) != 0 {
		t.Fatal("stale ranking")
	}
	if err := st.DeleteAll(); err != nil {
		t.Fatal(err)
	}
	if cache, e := st.LoadRankings(); e != nil || len(cache) != 0 {
		t.Fatal("cache survived deletion")
	}
}

func TestAutomaticInteractionLifecycle(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := server{store: st}
	if err := st.SaveTokens(model.TokenPair{AccessToken: "fake"}); err != nil {
		t.Fatal(err)
	}
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	owner := "owner"
	calls := map[string]int{}
	blocked := true
	http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
		body := ""
		code := 200
		switch r.URL.Path {
		case "/1.0/users/profile":
			body = `{"user":{"username":"` + owner + `"}}`
		case "/1.0/personalUpdate/single":
			body = `{"data":[{"id":"a","type":"ORIGINAL_POST","createdAt":"2024-01-01","likeCount":1},{"id":"b","type":"REPOST","createdAt":"2023-01-01","likeCount":1}]}`
		case "/1.0/originalPosts/listLikedUsers", "/1.0/reposts/listLikedUsers":
			var in struct{ ID string }
			if json.NewDecoder(r.Body).Decode(&in) != nil {
				t.Fatal("bad request")
			}
			calls[in.ID]++
			if blocked && in.ID == "b" {
				code = 400
			} else {
				body = `{"data":[{"username":"reader","screenName":"PrivateFixture"}]}`
			}
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	syncAll := func() string {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/sync", strings.NewReader(`{"username":"owner"}`))
		r.Header.Set("Accept", ndjson)
		s.routes().ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"stage":"interactions"`) {
			t.Fatal(w.Body)
		}
		return w.Body.String()
	}
	if !strings.Contains(syncAll(), errInteractionNetwork.Error()) {
		t.Fatal("interruption hidden")
	}
	d, err := st.LoadDataset()
	if err != nil || len(d.Posts) != 2 {
		t.Fatal("archive not saved")
	}
	id := progressID("owner", d.Posts[0])
	if rows, e := st.LoadProgress(id); e != nil || len(rows) != 1 {
		t.Fatal("missing checkpoint")
	}
	files, _ := filepath.Glob(filepath.Join(st.Dir, "interaction-progress", "*.bin"))
	if len(files) != 1 {
		t.Fatal(files)
	}
	b, e := os.ReadFile(files[0])
	if e != nil || strings.Contains(string(b), "PrivateFixture") {
		t.Fatal("plaintext progress")
	}
	if id == progressID("other", d.Posts[0]) {
		t.Fatal("shared account checkpoint")
	}
	changed := d.Posts[0]
	changed.LikeCount++
	if id == progressID("owner", changed) {
		t.Fatal("stale post checkpoint")
	}
	blocked = false
	if !strings.Contains(syncAll(), `"interactionWarning":""`) || calls["a"] != 1 || calls["b"] != 2 {
		t.Fatal("did not resume", calls)
	}
	if _, e := st.LoadProgress(id); !os.IsNotExist(e) {
		t.Fatal("checkpoint retained")
	}
	d, _ = st.LoadDataset()
	for _, y := range []int{2023, 2024} {
		report := yb.Build(d, y, time.Local)
		applyRanking(st, d, &report, time.Local)
		if !completeInteractions(report) || len(report.Partners) != 1 {
			t.Fatal("missing annual ranking", y)
		}
	}
	owner = "other"
	if err := s.collectInteractions(context.Background(), 0, d, 2024, time.Local, nil); err != errInteractionAuth || calls["a"] != 1 {
		t.Fatal("wrong owner reached interaction endpoint")
	}
	owner = "owner"
	if err := st.SaveRankings(map[string]json.RawMessage{}); err != nil {
		t.Fatal(err)
	}
	export := func(offline bool) {
		dir := filepath.Join(t.TempDir(), "out")
		args := []string{"yearbook", "export", "--source", "archive", "--year", "2023", "--require-current", "--data-dir", st.Dir, "--no-photo", "--no-browser", "--out", dir}
		if offline {
			args = append(args, "--offline")
		}
		if err := yearbookCommand(args); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, "即刻年鉴-2023.md"))
		if err != nil || strings.Contains(string(b), "PrivateFixture") == offline {
			t.Fatal("wrong export coverage")
		}
	}
	export(true)
	if calls["b"] != 2 {
		t.Fatal("offline contacted API")
	}
	export(false)
	export(false)
	if calls["b"] != 3 || calls["a"] != 1 {
		t.Fatal("wrong year or cache miss", calls)
	}
}

func TestInteractionRetryAndPartialCoverage(t *testing.T) {
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	d := model.Dataset{Source: "jike_private_api", Profile: model.Profile{Username: "owner"}, Posts: []model.Post{
		{ID: "p", Type: "ORIGINAL_POST", CreatedAt: "2022-02-02", LikeCount: 2},
	}}
	if st.SaveDataset(d) != nil || st.SaveTokens(model.TokenPair{AccessToken: "fixture"}) != nil {
		t.Fatal("setup")
	}
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	pages := 0
	http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
		code := 200
		body := `{"user":{"username":"owner"}}`
		if r.URL.Path == "/1.0/originalPosts/listLikedUsers" {
			pages++
			switch pages {
			case 1:
				code = 503
			case 2:
				body = `{"data":[{"username":"one","screenName":"甲"}]}`
			default:
				body = `{"data":[{"username":"one","screenName":"甲"},{"username":"two","screenName":"乙"}]}`
			}
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	s := server{store: st}
	if err := s.collectInteractions(context.Background(), 0, d, 0, time.Local, nil); err != errInteractionPartial || pages != 2 {
		t.Fatal(err, pages)
	}
	b := yb.Build(d, 2022, time.Local)
	applyRanking(st, d, &b, time.Local)
	if b.Coverage.Likes != 1 || completeInteractions(b) {
		t.Fatal("partial not surfaced")
	}
	if err := s.collectInteractions(context.Background(), 0, d, 2022, time.Local, nil); err != nil {
		t.Fatal(err)
	}
	applyRanking(st, d, &b, time.Local)
	if !completeInteractions(b) || pages != 3 {
		t.Fatal("partial not retried")
	}
	if err := st.SaveProgress(progressID("owner", d.Posts[0]), []model.Received{}); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteAll(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(st.Dir, "interaction-progress")); !os.IsNotExist(err) {
		t.Fatal("progress survived deletion")
	}
}

func TestLiveRankingKeepsExtraEventsWithoutMaskingGaps(t *testing.T) {
	original := http.DefaultTransport
	defer func() { http.DefaultTransport = original }()
	http.DefaultTransport = rescanTransport(func(r *http.Request) (*http.Response, error) {
		body := ""
		switch r.URL.Path {
		case "/1.0/originalPosts/listLikedUsers":
			body = `{"data":[{"username":"a","screenName":"甲"},{"username":"b","screenName":"乙"}]}`
		case "/1.0/comments/listPrimary":
			body = `{"data":[{"id":"one","user":{"username":"a","screenName":"甲"},"replyCount":1}]}`
		case "/1.0/comments/list":
			body = `{"data":[{"id":"one","user":{"username":"a","screenName":"甲"}},{"id":"two","user":{"username":"a","screenName":"甲"}}]}`
		default:
			t.Fatal(r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	p := model.Post{ID: "one", Type: "ORIGINAL_POST", CreatedAt: "2019-01-01", LikeCount: 1, CommentCount: 1}
	client := jike.New(model.TokenPair{AccessToken: "fixture"})
	rows, err := client.Received(context.Background(), p, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	posts := []model.Post{p, p}
	posts[0].Received = rows
	posts[1].ID = "two"
	b := liveRanking(posts, model.Profile{Username: "owner"}, 2019, time.Local)
	if b.Likes != 2 || b.Comments != 2 || b.Coverage.Likes != 2 || b.Coverage.Comments != 2 || b.Coverage.ExtraLikes != 1 || b.Coverage.ExtraComments != 1 || completeInteractions(b) {
		t.Fatalf("mismatched per-post totals: %+v", b.Coverage)
	}
	if len(b.Partners) != 2 || b.Partners[0].Score != 7 || posts[0].LikeCount != 1 || posts[0].CommentCount != 1 {
		t.Fatal("discarded real events or mutated archive")
	}
}
