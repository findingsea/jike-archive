package main

import (
	"errors"
	"jike-insight/internal/analytics"
	"jike-insight/internal/model"
	"net/http"
	"strings"
)

// The demo namespace has no reference to the live server or its Store. Unknown
// endpoints and all mutations fail closed, including routes added in the future.
func serveDemoAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" && r.Method != "HEAD" {
		fail(w, 403, errors.New("示例为只读模式，请先返回真实档案"))
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/demo")
	switch path {
	case "/api/archive", "/api/demo":
		writeJSON(w, 200, analytics.Build(demoDataset()))
	case "/api/status":
		writeJSON(w, 200, model.AppStatus{HasArchive: true, Source: "demo"})
	case "/api/publication":
		writeJSON(w, 200, defaultPublication())
	case "/api/export":
		data := demoDataset()
		w.Header().Set("Content-Disposition", `attachment; filename="jike-demo-source.json"`)
		if r.URL.Query().Get("format") == "archive" {
			w.Header().Set("Content-Disposition", `attachment; filename="jike-demo-archive.json"`)
			writeJSON(w, 200, analytics.Build(data))
			return
		}
		writeJSON(w, 200, data)
	case "/api/annual", "/api/annual/photo":
		q := r.URL.Query()
		q.Set("demo", "1")
		r = r.Clone(r.Context())
		r.URL.RawQuery = q.Encode()
		demo := server{}
		if path == "/api/annual" {
			demo.annualReport(w, r)
		} else {
			demo.annualPhoto(w, r)
		}
	default:
		fail(w, 403, errors.New("示例模式不可访问个人账号、备份或公开快照"))
	}
}
