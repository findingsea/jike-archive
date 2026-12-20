package yearbook

import (
	"jike-insight/internal/model"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestYearbookLocalCalendarAndSelection(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*60*60)
	const pic = "https://cdn.ruguoapp.com/p.jpg"
	data := model.Dataset{Posts: []model.Post{
		{CreatedAt: "2022-02-01", LikeCount: 100},
		{CreatedAt: "2024-12-31T15:59:59Z", LikeCount: 9, CommentCount: 2, RepostCount: 1},
		{ID: "a", CreatedAt: "2024-12-31T16:00:00Z", Type: "ORIGINAL_POST", Content: "  今天咖啡 Go go! ☕️  ", LikeCount: 4, CommentCount: 1, Topic: &model.Topic{Content: " 咖啡 "}, Raw: map[string]any{"pictures": []any{map[string]any{"largePicUrl": pic}}}},
		{ID: "b", CreatedAt: "2025-01-01 03:10:00", Type: "ORIGINAL_POST", Content: "今天咖啡和摄影，写下一段更长的文字。", CommentCount: 3, Topic: &model.Topic{Content: "摄影"}, Pictures: []model.Picture{{ThumbnailURL: "https://cdn.ruguoapp.com/other"}}},
		{ID: "c", CreatedAt: "2025-12-31", Type: "REPOST", Content: strings.Repeat("转发", 30), LikeCount: 2, RepostCount: 9, Topic: &model.Topic{Content: "咖啡"}, Pictures: []model.Picture{{PicURL: "http://localhost/secret"}}},
		{CreatedAt: "bad", Content: "must not count", LikeCount: 50},
	}}
	b := Build(data, 0, loc)
	if !reflect.DeepEqual(b.Years, []int{2025, 2024, 2022}) || b.Year != 2025 || b.Months != [12]int{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1} || b.annualCounts != (annualCounts{Posts: 3, Days: 2, Likes: 6, Comments: 4, Reposts: 9}) {
		t.Fatalf("wrong calendar totals: years=%v months=%v counts=%+v", b.Years, b.Months, b.annualCounts)
	}
	chars := 0
	for _, p := range data.Posts[2:5] {
		chars += utf8.RuneCountInString(strings.TrimSpace(p.Content))
	}
	if b.Chars != chars {
		t.Fatalf("chars %d want %d", b.Chars, chars)
	}
	if b.Previous == nil || *b.Previous != (annualCounts{Posts: 1, Days: 1, Likes: 9, Comments: 2, Reposts: 1}) {
		t.Fatalf("previous %+v", b.Previous)
	}
	if Build(data, 2024, loc).Previous != nil {
		t.Fatal("skipped missing 2023")
	}
	if b.BestText != nil || b.BestMoment == nil || b.BestMoment.Content != data.Posts[4].Content || b.BestMoment.ImageURL != "" || b.BestImage == nil || b.BestImage.ImageURL != pic || b.BestImage.Date != "2025-01-01" {
		t.Fatalf("wrong selections: text=%+v moment=%+v image=%+v", b.BestText, b.BestMoment, b.BestImage)
	}
	if !reflect.DeepEqual(b.Circles, []annualCircle{{"咖啡", 2}, {"摄影", 1}}) {
		t.Fatalf("wrong circles %+v", b.Circles)
	}
	if b.MBTI.Code != "" || len(b.MBTI.Reasons) == 0 {
		t.Fatal("small sample generated MBTI")
	}
}
func TestYearbookTiesAndKeywords(t *testing.T) {
	p := model.Post{Type: "ORIGINAL_POST", CreatedAt: "2024-03-01", ID: "b", Content: "乙", Pictures: []model.Picture{{PicURL: "https://cdn.ruguoapp.com/a"}}}
	a := p
	a.ID = "a"
	a.Content = "甲"
	c := p
	c.ID = "0"
	c.CreatedAt = "2024-03-02"
	c.Content = "丙"
	for _, posts := range [][]model.Post{{p, a, c}, {c, a, p}} {
		b := Build(model.Dataset{Posts: posts}, 0, time.UTC)
		for _, m := range []*annualMoment{b.BestMoment, b.BestImage} {
			if m == nil || m.Content != "甲" {
				t.Fatalf("unstable tie: %+v", m)
			}
		}
	}
	counts := map[string]int{}
	countAnnualKeywords(counts, "今天的咖啡咖啡 和 跑步 the Go GO is https://example.org/private")
	countAnnualKeywords(counts, "我们喜欢咖啡和摄影，with Rust")
	want := map[string]int{"咖啡": 2, "跑步": 1, "go": 1, "摄影": 1, "rust": 1}
	if !reflect.DeepEqual(counts, want) {
		t.Errorf("got %v want %v", counts, want)
	}
}
func TestYearbookMBTIRules(t *testing.T) {
	b := Report{annualCounts: annualCounts{Posts: 8, Days: 2}, Chars: 640, Circles: make([]annualCircle, 3), Months: [12]int{1, 1, 1, 1, 1, 3}}
	if m := annualPersonality(b, 4); m.Code != "ENTJ" || len(m.Reasons) != 4 {
		t.Fatal(m)
	}
	b.Circles = b.Circles[:2]
	b.Chars--
	b.Months[0] = 0
	if m := annualPersonality(b, 3); m.Code != "ISFP" {
		t.Fatal(m)
	}
}

func TestYearHourPartners(t *testing.T) {
	p := model.Post{CreatedAt: "2024-12-31T16:00:00Z", LikeCount: 4, CommentCount: 11, Received: []model.Received{
		{Username: "self", ScreenName: "本人", Likes: 1, Comments: 7}, {Username: "a", ScreenName: "同名", Likes: 1, Comments: 1}, {Username: "b", ScreenName: "同名", Likes: 1, Comments: 0}, {Username: "c", ScreenName: "丙", Likes: 0, Comments: 2}, {Username: "d", ScreenName: "丁", Likes: 1, Comments: 1},
	}, Raw: map[string]any{"mentionUsers": []any{map[string]any{"screenName": "提及对象"}}}}
	old := p
	old.CreatedAt = "2024-01-01"
	b := Build(model.Dataset{Profile: model.Profile{Username: "self"}, Posts: []model.Post{p, old}}, 2025, time.FixedZone("UTC+8", 28800))
	if b.Hours[0] != 1 || b.Likes != 4 || b.Comments != 11 || b.Coverage.Likes != 4 || b.Coverage.Comments != 11 ||
		!reflect.DeepEqual(b.Partners, []YearPartner{{"丙", 0, 2, 6}, {"丁", 1, 1, 4}, {"同名", 1, 1, 4}}) {
		t.Fatalf("%+v %+v", b.Partners, b.Coverage)
	}
}

func TestYearbookDailyPosts(t *testing.T) {
	d := model.Dataset{Posts: []model.Post{{CreatedAt: "2024-02-29"}, {CreatedAt: "2024-02-28T16:00:00Z"}, {CreatedAt: "2024-12-31"}, {CreatedAt: "2024-12-31T16:00:00Z"}, {CreatedAt: "invalid"}}}
	loc := time.FixedZone("UTC+8", 28800)
	b := Build(d, 2024, loc)
	if len(b.DailyPosts) != 366 || b.DailyPosts[59] != 2 || b.DailyPosts[365] != 1 || b.Posts != 3 {
		t.Fatal("incorrect leap-year calendar")
	}
	b = Build(d, 2025, loc)
	if len(b.DailyPosts) != 365 || b.DailyPosts[0] != 1 || b.Posts != 1 {
		t.Fatal("incorrect year boundary")
	}
}

func TestYearbookFiltersGenericKeywordsWithoutBreakingSpecificTopics(t *testing.T) {
	counts := map[string]int{}
	countAnnualKeywords(counts, "这个时候 我觉得 设计 模式，最近有很多想法。#设计#")
	if len(counts) != 0 {
		t.Fatal(counts)
	}
	countAnnualKeywords(counts, "交互设计和商业模式。手冲咖啡、手冲咖啡；阅读《三体》，#城市观鸟#。")
	countAnnualKeywords(counts, "昨天又读《三体》。")
	want := map[string]int{"交互设计": 1, "商业模式": 1, "手冲咖啡": 1, "阅读": 1, "三体": 2, "城市观鸟": 1}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("got %v; want %v", counts, want)
	}
}

func TestBestTextOnly(t *testing.T) {
	base := model.Post{ID: "a", Content: "胜出", Type: "ORIGINAL_POST", CreatedAt: "2025-01-01", CommentCount: 6}
	long := base
	long.ID = "b"
	long.Content = "更长但互动较少的文字"
	long.CommentCount = 5
	posts := []model.Post{long, base}
	for _, key := range []string{"video", "audio", "pictures", "linkInfo"} {
		p := base
		p.ID = key
		p.Content = "附件说明"
		p.CommentCount = 100
		p.Raw = map[string]any{key: []any{map[string]any{"key": "unavailable"}}}
		posts = append(posts, p)
	}
	p := base
	p.ID = "img"
	p.Content = "图片说明"
	p.LikeCount = 1000
	p.Pictures = []model.Picture{{PicURL: "https://cdnv2.ruguoapp.com/example.jpg"}}
	posts = append(posts, p)
	b := Build(model.Dataset{Posts: posts}, 2025, time.UTC)
	if b.BestText == nil || b.BestText.Content != base.Content || b.BestImage == nil || b.BestImage.Content != p.Content {
		t.Fatal("text and photo selection must stay separate")
	}
}
