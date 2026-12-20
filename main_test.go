package main

import (
	"bytes"
	"testing"
)

func TestExportOnly(t *testing.T) {
	a := newPrivacyApp(t)
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		a.call(method, "/api/publication", "", nil, 404)
	}
	a.call("GET", "/api/public/archive", "", nil, 404)
	for _, path := range []string{"/", "/demo/", "/api/status", "/demo/api/status", "/assets/app.js"} {
		body := a.call("GET", path, "", nil, 200)
		for _, key := range []string{"公开档案", "hasPublication", "publishView", "publicView", "navigator.share"} {
			if bytes.Contains(body, []byte(key)) {
				t.Fatalf("%s still contains %s", path, key)
			}
		}
	}
}
