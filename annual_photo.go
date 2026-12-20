package main

import (
	"context"
	"fmt"
	"io"
	yb "jike-insight/internal/yearbook"
	"net/http"

	"time"
)

// Keep exported canvases origin-clean. The remote URL must come from the
// selected annual post, never from a request parameter. No account headers.
var annualCDN = yb.AllowedImageURL

func fetchAnnualImage(ctx context.Context, raw string) ([]byte, string, error) {
	if !annualCDN(raw) {
		return nil, "", fmt.Errorf("图片不是支持的即刻图床地址")
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return nil, "", err
	}
	client := &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 2 || !annualCDN(r.URL.String()) {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, "", fmt.Errorf("图片不可用")
	}
	const max = 12 << 20
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil || len(b) > max {
		return nil, "", fmt.Errorf("无法读取图片或图片过大")
	}
	typ := http.DetectContentType(b)
	switch typ {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return b, typ, nil
	}
	return nil, "", fmt.Errorf("不是支持的图片格式")
}

func serveYearbookPhoto(w http.ResponseWriter, r *http.Request, raw string, demo bool) {
	if demo {
		if raw != "https://cdn.ruguoapp.com/yearbook-demo-illustration.png" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml")
		b, err := webFS.ReadFile("web/demo-yearbook.svg")
		if err != nil {
			http.Error(w, "示例图片缺失", 500)
			return
		}
		_, _ = w.Write(b)
		return
	}
	b, typ, err := fetchAnnualImage(r.Context(), raw)
	if err != nil {
		http.Error(w, "年度图片暂不可用", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", typ)
	_, _ = w.Write(b)
}
