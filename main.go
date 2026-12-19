package main

import (
	"context"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	qrcode "github.com/skip2/go-qrcode"

	"jike-insight/internal/analytics"
	"jike-insight/internal/jike"
	"jike-insight/internal/model"
	"jike-insight/internal/store"
)

//go:embed web/*
var webFS embed.FS

type server struct {
	backupBytes int64 // applies only to raw backup export/restore
	store       *store.Store
	mu          sync.Mutex
	sessions    map[string]time.Time
	pending     importPreview // guarded by mu; invalidated on dataset writes or reset
	// epoch increments on every deleteData/logout so in-flight sync/auth can
	// detect that their writes would resurrect data the user just cleared.
	epoch   atomic.Int64
	syncing atomic.Bool
}

func main() {
	if len(os.Args) > 1 {
		if err := yearbookCommand(os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	dataDir, err := appDataDir()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	backupBytes, err := configuredBackupBytes()
	if err != nil {
		log.Fatal(err)
	}
	s := &server{store: st, backupBytes: backupBytes, sessions: map[string]time.Time{}}
	httpServer := &http.Server{
		Addr: "127.0.0.1:8787", Handler: s.routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, IdleTimeout: 120 * time.Second,
	}
	go func() {
		log.Printf("即刻档案运行于 http://127.0.0.1:8787")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(shutdown)
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /demo/{$}", s.index)
	mux.HandleFunc("/demo/api/", serveDemoAPI)
	mux.HandleFunc("GET /assets/app.css", s.asset("web/app.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /assets/app.js", s.asset("web/app.js", "application/javascript; charset=utf-8"))
	// State-changing endpoints get a same-origin guard; read endpoints stay open
	// so the visitor page and assets work without an Origin header.
	mux.Handle("POST /api/auth/start", sameOriginOnly(http.HandlerFunc(s.authStart)))
	mux.HandleFunc("GET /api/auth/poll", s.authPoll)
	mux.Handle("POST /api/sync", sameOriginOnly(http.HandlerFunc(s.syncArchive)))
	mux.HandleFunc("GET /assets/annual-cards.js", s.asset("web/annual-cards.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /assets/town-map.js", s.asset("web/town-map.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /assets/yearbook-export.js", s.asset("web/yearbook-export.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /assets/annual.js", s.asset("web/annual.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("GET /assets/annual.css", s.asset("web/annual.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /api/annual", s.annualReport)
	mux.HandleFunc("GET /api/annual/photo", s.annualPhoto)
	mux.HandleFunc("GET /api/archive", s.getArchive)
	mux.HandleFunc("GET /api/demo", s.demo)
	mux.Handle("POST /api/import", sameOriginOnly(http.HandlerFunc(s.importData)))
	mux.HandleFunc("GET /api/export", s.exportData)
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("GET /api/me", s.me)
	mux.HandleFunc("GET /api/publication", s.getPublication)
	mux.Handle("PUT /api/publication", sameOriginOnly(http.HandlerFunc(s.savePublication)))
	mux.Handle("DELETE /api/publication", sameOriginOnly(http.HandlerFunc(s.deletePublication)))
	mux.HandleFunc("GET /api/public/archive", s.publicArchive)
	mux.Handle("DELETE /api/data", sameOriginOnly(http.HandlerFunc(s.deleteData)))
	mux.Handle("POST /api/logout", sameOriginOnly(http.HandlerFunc(s.logout)))

	mux.HandleFunc("GET /api/import/previous", s.previousBackup)
	return secureHeaders(mux)
}

func appDataDir() (string, error) {
	// JIKE_DATA_DIR lets a sandboxed/running context override the default
	// user config dir (which may be outside the allowed write area).
	if d := os.Getenv("JIKE_DATA_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "jike-archive"), nil
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		// Keep the demo path on same-origin navigation/downloads only. A stray
		// absolute API link in a future demo control must not reach live data.
		if strings.HasPrefix(r.URL.Path, "/demo/") {
			w.Header().Set("Referrer-Policy", "same-origin")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if u, err := url.Parse(r.Referer()); err == nil && strings.HasPrefix(u.Path, "/demo/") {
				fail(w, 403, fmt.Errorf("示例页面不能访问真实档案"))
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		// 'unsafe-inline' in style-src is required because the client renders
		// charts (treemap, bars, heatmap) with inline style="…" attributes.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: https:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; font-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// sameOriginOnly rejects state-changing requests whose Origin/Referer, when
// present, is not this local service. Browsers send Origin on cross-origin
// form posts and fetch, so this blocks CSRF against the loopback server.
func sameOriginOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		referer := r.Header.Get("Referer")
		if origin != "" && !isLocalOrigin(origin, r.Host) {
			fail(w, http.StatusForbidden, fmt.Errorf("跨站请求被拒绝"))
			return
		}
		if referer != "" && !isLocalOrigin(referer, r.Host) {
			fail(w, http.StatusForbidden, fmt.Errorf("跨站请求被拒绝"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isLocalOrigin(s, host string) bool {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme != "http" || u.User != nil || u.Host != host {
		return false
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

func (s *server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" && r.URL.Query().Get("demo") == "1" {
		http.Redirect(w, r, "/demo/", http.StatusTemporaryRedirect)
		return
	}
	b, _ := webFS.ReadFile("web/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(b)
}

func (s *server) asset(path, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		b, err := webFS.ReadFile(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(b)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 16<<20))
	if err := dec.Decode(v); err != nil {
		return err
	}
	// Reject trailing garbage so "{} junk" or a concatenated stream is not
	// silently accepted after the first value.
	if dec.More() {
		return fmt.Errorf("请求体包含多余内容")
	}
	return nil
}

func fail(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

func (s *server) authStart(w http.ResponseWriter, r *http.Request) {
	epoch := s.epoch.Load()
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	uuid, err := jike.CreateSession(ctx)
	if err != nil {
		fail(w, http.StatusBadGateway, fmt.Errorf("无法创建扫码会话；可以先导入 JSON 或体验示例档案：%w", err))
		return
	}
	png, err := qrcode.Encode(jike.QRPayload(uuid), qrcode.Medium, 512)
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	s.mu.Lock()
	if s.epoch.Load() != epoch {
		s.mu.Unlock()
		fail(w, 409, fmt.Errorf("登录已取消"))
		return
	}
	if s.sessions == nil {
		s.sessions = make(map[string]time.Time)
	}
	s.sessions[uuid] = time.Now().Add(3 * time.Minute)
	// Prune expired sessions opportunistically to avoid unbounded growth when
	// users create QR codes and never scan them.
	now := time.Now()
	for k, exp := range s.sessions {
		if now.After(exp) {
			delete(s.sessions, k)
		}
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"session":   uuid,
		"qr":        "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
		"expiresIn": 180,
	})
}

func (s *server) authPoll(w http.ResponseWriter, r *http.Request) {
	uuid := r.URL.Query().Get("session")
	if uuid == "" {
		fail(w, http.StatusBadRequest, fmt.Errorf("缺少扫码会话"))
		return
	}
	s.mu.Lock()
	expiry, ok := s.sessions[uuid]
	epoch := s.epoch.Load()
	s.mu.Unlock()
	if !ok || time.Now().After(expiry) {
		fail(w, http.StatusGone, fmt.Errorf("二维码已过期"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 185*time.Second)
	defer cancel()
	tokens, err := jike.WaitForConfirmation(ctx, uuid)
	if err != nil {
		fail(w, http.StatusRequestTimeout, err)
		return
	}
	s.mu.Lock()
	_, active := s.sessions[uuid]
	if s.epoch.Load() != epoch || !active {
		s.mu.Unlock()
		fail(w, http.StatusConflict, fmt.Errorf("登录已取消"))
		return
	}
	err = s.store.SaveTokens(tokens)
	if err == nil {
		clear(s.sessions)
		s.epoch.Add(1)
	}
	s.mu.Unlock()
	if err != nil {
		fail(w, 500, fmt.Errorf("本地保存凭证失败：%w", err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "已连接；凭证仅加密保存在本机"})
}

func (s *server) syncArchive(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		MaxPages int    `json:"maxPages"`
	}
	if err := readJSON(r, &in); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if in.Username == "" || len(in.Username) > 128 {
		fail(w, http.StatusBadRequest, fmt.Errorf("请输入有效的即刻用户名"))
		return
	}
	if !s.syncing.CompareAndSwap(false, true) {
		fail(w, http.StatusConflict, fmt.Errorf("已有扫描正在进行，请稍后再试"))
		return
	}
	defer s.syncing.Store(false)
	epoch := s.epoch.Load()
	tokens, err := s.store.LoadTokens()
	if err != nil {
		fail(w, http.StatusUnauthorized, fmt.Errorf("请先扫码连接即刻"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	client := jike.New(tokens)
	out := newSyncResponse(w, r)
	if err := out.progress("profile", 0, 0); err != nil {
		return
	}
	profile, err := client.Profile(ctx, in.Username)
	if err != nil {
		out.fail(http.StatusBadGateway, fmt.Errorf("读取个人资料失败：%w", err))
		return
	}
	if err := out.progress("scan", 0, 0); err != nil {
		return
	}
	pages := 0
	posts, truncated, err := client.AllPosts(ctx, in.Username, in.MaxPages, func(page, records int) error {
		pages = page
		return out.progress("scan", page, records)
	})
	if err != nil {
		out.fail(http.StatusBadGateway, fmt.Errorf("建立档案失败：%w", err))
		return
	}
	if truncated {
		out.fail(http.StatusConflict, fmt.Errorf("扫描达到分页上限，未替换本地档案"))
		return
	}
	if err := validateArchivePosts(posts); err != nil {
		status := http.StatusBadGateway // malformed records came from the upstream, not the caller
		if err == errEmptyArchive || err == errBackupPosts {
			status = http.StatusConflict
		}
		out.fail(status, fmt.Errorf("同步未保存，原档案未改变：%w", err))
		return
	}
	data := model.Dataset{Profile: profile, Posts: posts, SyncedAt: time.Now(), Source: "jike_private_api", ScanReachedEnd: true, Schema: 2}
	if err := out.progress("analyze", pages, len(posts)); err != nil {
		return
	}
	archive := analytics.Build(data)
	if err := out.progress("save", pages, len(posts)); err != nil {
		return
	}
	if err := ctx.Err(); err != nil {
		out.fail(http.StatusRequestTimeout, err)
		return
	}
	s.mu.Lock()
	if s.epoch.Load() != epoch {
		s.mu.Unlock()
		out.fail(http.StatusConflict, fmt.Errorf("档案状态已改变，未替换本地档案"))
		return
	}
	err = s.store.SaveTokens(client.Tokens())
	if err == nil {
		err = s.store.SaveDataset(data)
	}
	if err == nil {
		s.pending = importPreview{}
	}
	s.mu.Unlock()
	if err != nil {
		out.fail(500, err)
		return
	}
	out.done(archive, pages, len(posts))
}

func (s *server) getArchive(w http.ResponseWriter, _ *http.Request) {
	data, err := s.store.LoadDataset()
	if err != nil {
		fail(w, http.StatusNotFound, fmt.Errorf("还没有档案；可以连接即刻、导入 JSON 或体验示例档案"))
		return
	}
	writeJSON(w, http.StatusOK, analytics.Build(data))
}

func (s *server) status(w http.ResponseWriter, _ *http.Request) {
	status := model.AppStatus{
		HasPreviousBackup: s.store.HasPreviousBackup(),
		HasArchive:        s.store.HasDataset(),
		HasCredentials:    s.store.HasTokens(),
		HasPublication:    s.store.HasPublication(),
	}
	if status.HasArchive {
		if data, err := s.store.LoadDataset(); err == nil {
			status.Source = data.Source
			status.LastSyncedAt = data.SyncedAt
		}
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	epoch := s.epoch.Load()
	tokens, err := s.store.LoadTokens()
	if err != nil {
		fail(w, http.StatusUnauthorized, fmt.Errorf("请先扫码连接即刻"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	client := jike.New(tokens)
	profile, err := client.Self(ctx)
	if err != nil {
		fail(w, http.StatusBadGateway, fmt.Errorf("自动获取账号信息失败：%w", err))
		return
	}
	// Check and persist under the same lock as logout, deletion and QR login.
	s.mu.Lock()
	if s.epoch.Load() != epoch {
		s.mu.Unlock()
		fail(w, 409, fmt.Errorf("登录状态已改变"))
		return
	}
	if client.Tokens() != tokens {
		err = s.store.SaveTokens(client.Tokens())
	}
	s.mu.Unlock()
	if err != nil {
		fail(w, http.StatusInternalServerError, fmt.Errorf("保存凭证失败：%w", err))
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (s *server) exportData(w http.ResponseWriter, r *http.Request) {
	data, err := s.store.LoadDataset()
	if err != nil {
		fail(w, http.StatusNotFound, err)
		return
	}
	format := r.URL.Query().Get("format")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if format == "archive" {
		w.Header().Set("Content-Disposition", "attachment; filename=jike-archive.json")
		_ = json.NewEncoder(w).Encode(analytics.Build(data))
		return
	}
	s.writeBackup(w, data)
}

func (s *server) getPublication(w http.ResponseWriter, _ *http.Request) {
	publication, err := s.store.LoadPublication()
	if err != nil {
		writeJSON(w, http.StatusOK, defaultPublication())
		return
	}
	writeJSON(w, http.StatusOK, publication)
}

func (s *server) savePublication(w http.ResponseWriter, r *http.Request) {
	epoch := s.epoch.Load()
	var publication model.Publication
	if err := readJSON(r, &publication); err != nil {
		fail(w, http.StatusBadRequest, err)
		return
	}
	if publication.Visibility != "link" && publication.Visibility != "public" {
		fail(w, http.StatusBadRequest, fmt.Errorf("可见范围无效"))
		return
	}
	if utf8.RuneCountInString(publication.DisplayName) > 80 || utf8.RuneCountInString(publication.Bio) > 240 {
		fail(w, http.StatusBadRequest, fmt.Errorf("公开档案文字过长"))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.epoch.Load() != epoch || !s.store.HasDataset() {
		fail(w, 409, fmt.Errorf("档案状态已改变，请刷新后重试"))
		return
	}
	now := time.Now()
	if old, err := s.store.LoadPublication(); err == nil && !old.PublishedAt.IsZero() {
		publication.PublishedAt = old.PublishedAt
	} else {
		publication.PublishedAt = now
	}
	publication.UpdatedAt = now
	if err := s.store.SavePublication(publication); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	data, err := s.store.LoadDataset()
	if err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.store.SaveSnapshot(buildSnapshot(data, publication)); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, publication)
}

func (s *server) deletePublication(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.DeletePublication(); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	if err := s.store.DeleteSnapshot(); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// buildSnapshot produces the frozen, minimized public payload. It contains only
// what the owner chose to reveal; the raw dataset and tokens are never included.
func buildSnapshot(data model.Dataset, publication model.Publication) model.PublicArchive {
	archive := analytics.Build(data)
	out := model.PublicArchive{
		DisplayName: publication.DisplayName,
		Bio:         publication.Bio,
		Visibility:  publication.Visibility,
		HideExact:   publication.HideExactNumbers,
		PublishedAt: publication.PublishedAt,
		UpdatedAt:   publication.UpdatedAt,
		Sections:    publication.VisibleSections,
	}
	if publication.VisibleSections["persona"] {
		out.Persona = archive.Persona
		out.PersonaLine = archive.PersonaLine
	}
	if publication.VisibleSections["summary"] && !publication.HideExactNumbers {
		out.PostCount = archive.PostCount
		out.ActiveDays = archive.ActiveDays
		out.YearsActive = archive.YearsActive
	}
	if publication.VisibleSections["interests"] {
		for _, circle := range archive.InterestMaps["all"].Circles {
			if !publication.VisibleCircles[circle.Name] {
				continue
			}
			pc := model.PublicCircle{Name: circle.Name, Share: circle.Share}
			if !publication.HideExactNumbers {
				pc.Count = circle.Count
			}
			out.VisibleCircles = append(out.VisibleCircles, pc)
		}
	}
	return out
}

func (s *server) publicArchive(w http.ResponseWriter, _ *http.Request) {
	// Serve the frozen snapshot so later sync/import changes are not exposed
	// until the owner explicitly re-publishes.
	s.mu.Lock()
	defer s.mu.Unlock()
	pub, err := s.store.LoadPublication()
	if err != nil {
		fail(w, 404, fmt.Errorf("公开档案尚未发布或已撤回"))
		return
	}
	snap, err := s.store.LoadSnapshot()
	if err != nil || !snap.UpdatedAt.Equal(pub.UpdatedAt) {
		fail(w, http.StatusNotFound, fmt.Errorf("公开档案尚未发布或已撤回"))
		return
	}
	// Older published files may still contain the three numbers, even with
	// summary disabled. Filter the frozen copy, never rebuild from live data.
	if !snap.Sections["summary"] || snap.HideExact || !pub.VisibleSections["summary"] || pub.HideExactNumbers {
		snap.PostCount, snap.ActiveDays, snap.YearsActive = 0, 0, 0
	}
	writeJSON(w, http.StatusOK, snap)
}

func defaultPublication() model.Publication {
	return model.Publication{
		Visibility:      "link",
		NoIndex:         true,
		AllowDownload:   true,
		VisibleSections: map[string]bool{},
		VisibleCircles:  map[string]bool{},
	}
}

func (s *server) logout(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.epoch.Add(1)
	clear(s.sessions)
	s.pending = importPreview{}
	if err := s.store.DeleteTokens(); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) deleteData(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.epoch.Add(1)
	clear(s.sessions)
	s.pending = importPreview{}
	if err := s.store.DeleteAll(); err != nil {
		fail(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) demo(w http.ResponseWriter, _ *http.Request) {
	// Demo is read-only: generate in memory and return it, never persisting it
	// over the user's real dataset. Switching to demo no longer overwrites data.
	writeJSON(w, http.StatusOK, analytics.Build(demoDataset()))
}

type demoCircle struct {
	name  string
	count int
}

func demoDataset() model.Dataset {
	now := time.Now().UTC()
	circles := []demoCircle{
		{"产品经理的日常", 286}, {"AI 探索站", 214}, {"独立开发者", 146},
		{"城市生活指南", 98}, {"今天有什么好笑的", 76}, {"读书会", 54},
		{"跑步俱乐部", 41}, {"咖啡因患者", 32}, {"其他圈子", 29},
	}
	var posts []model.Post
	index := 0
	for ci, circle := range circles {
		for i := 0; i < circle.count; i++ {
			// Newer records are denser, so the 1y/3y maps visibly differ from all-time.
			monthsAgo := (i*7 + ci*5) % 72
			daysAgo := (i*11 + ci*3) % 27
			hour := (i*5 + ci*2) % 24
			t := now.AddDate(0, -monthsAgo, -daysAgo).Add(time.Duration(hour) * time.Hour)
			content := fmt.Sprintf("这是“%s”的第 %d 条示例表达，用于生成即刻档案。", circle.name, i+1)
			posts = append(posts, model.Post{
				ID: fmt.Sprintf("demo-%04d", index), Type: "ORIGINAL_POST", Content: content,
				CreatedAt: t.Format(time.RFC3339), Topic: &model.Topic{Content: circle.name},
				LikeCount: 5 + (i*13+ci*17)%180, CommentCount: 1 + (i*3+ci)%31, RepostCount: (i*5 + ci) % 14,
			})
			index++
		}
	}
	return model.Dataset{
		Profile: model.Profile{
			Username: "demo_jiker", ScreenName: "认真生活的即友", Bio: "产品、AI 与城市生活的长期观察者",
			FollowerCount: 4826, FollowingCount: 612,
		},
		Posts: posts, SyncedAt: now, Source: "demo", Schema: 2,
	}
}

func init() {
	if runtime.GOOS == "windows" {
		log.SetFlags(log.Ltime)
	}
}
