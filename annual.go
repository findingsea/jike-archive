package main

import (
	"errors"
	"jike-insight/internal/model"
	yb "jike-insight/internal/yearbook"
	"net/http"
	"os"
	"strconv"
	"time"
)

func (s *server) annualReport(w http.ResponseWriter, r *http.Request) {
	if b, ok := s.requestYearbook(w, r); ok {
		writeJSON(w, http.StatusOK, b)
	}
}
func (s *server) annualPhoto(w http.ResponseWriter, r *http.Request) {
	b, ok := s.requestYearbook(w, r)
	if !ok {
		return
	}
	if b.BestImage == nil {
		http.NotFound(w, r)
		return
	}
	serveYearbookPhoto(w, r, b.BestImage.ImageURL, r.URL.Query().Get("demo") == "1")
}
func (s *server) requestYearbook(w http.ResponseWriter, r *http.Request) (yb.Report, bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	q := r.URL.Query()
	year := 0
	if q.Has("year") {
		v := q.Get("year")
		n, err := strconv.Atoi(v)
		if err != nil || len(v) != 4 || n < 1000 || n > 9999 || len(q["year"]) != 1 {
			fail(w, 400, errors.New("年份应为四位数字"))
			return yb.Report{}, false
		}
		year = n
	}
	var data model.Dataset
	if q.Get("demo") == "1" {
		data = annualDemo(time.Local)
	} else {
		var err error
		data, err = s.store.LoadDataset()
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				fail(w, 404, errors.New("还没有本地档案"))
			} else {
				fail(w, 500, errors.New("无法读取本地档案"))
			}
			return yb.Report{}, false
		}
	}
	report := yb.Build(data, year, time.Local)
	applyRanking(s.store, data, &report, time.Local)
	return report, true
}

func annualDemo(loc *time.Location) model.Dataset {
	data := demoDataset()
	names := []string{"示例即友·阿川", "示例即友·小林", "示例即友·海盐"}
	for i := range data.Posts {
		p := &data.Posts[i]
		// Distribute the existing demo totals without changing post statistics.
		for j := 0; j < p.LikeCount; j++ {
			name := "示例即友·" + strconv.Itoa((i*37+j)%500)
			if j < len(names) && i%(j+2) != 0 {
				name = names[j]
			}
			p.Received = append(p.Received, model.Received{Username: name, ScreenName: name, Likes: 1})
		}
		for j := 0; j < p.CommentCount && len(p.Received) > 0; j++ {
			p.Received[(j+i%3)%len(p.Received)].Comments++
		}
	}
	seen := map[int]bool{}
	for i, p := range data.Posts {
		t, ok := yb.ParseTime(p.CreatedAt, loc)
		if ok && !seen[t.Year()] {
			seen[t.Year()] = true
			data.Posts[i].Pictures = []model.Picture{{PicURL: "https://cdn.ruguoapp.com/yearbook-demo-illustration.png"}}
		}
	}
	return data
}
