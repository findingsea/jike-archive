package analytics

import (
	"testing"
	"time"

	"jike-insight/internal/model"
)

func TestBuildArchiveAndInterestMaps(t *testing.T) {
	now := time.Now().UTC()
	data := model.Dataset{
		Profile:  model.Profile{ScreenName: "测试即友"},
		SyncedAt: now,
		Source:   "test",
		Posts: []model.Post{
			{ID: "1", Content: "第一条", CreatedAt: now.AddDate(0, -1, 0).Format(time.RFC3339), Topic: &model.Topic{Content: "产品"}, LikeCount: 10, CommentCount: 2, RepostCount: 1},
			{ID: "2", Content: "第二条", CreatedAt: now.AddDate(0, -2, 0).Format(time.RFC3339), Topic: &model.Topic{Content: "产品"}, LikeCount: 20, CommentCount: 4, RepostCount: 2},
			{ID: "3", Content: "第三条", CreatedAt: now.AddDate(-2, 0, 0).Format(time.RFC3339), Topic: &model.Topic{Content: "生活"}, LikeCount: 5, CommentCount: 1},
			{ID: "4", Content: "很久以前", CreatedAt: now.AddDate(-5, 0, 0).Format(time.RFC3339), Topic: &model.Topic{Content: "读书"}, LikeCount: 3},
		},
	}
	a := Build(data)
	if a.PostCount != 4 || a.TotalLikes != 38 || a.TotalComments != 7 || a.TotalReposts != 3 {
		t.Fatalf("unexpected totals: %+v", a)
	}
	all := a.InterestMaps["all"]
	if all.TotalPosts != 4 || len(all.Circles) != 3 {
		t.Fatalf("all interest map: %+v", all)
	}
	if all.Circles[0].Name != "产品" || all.Circles[0].Count != 2 || all.Circles[0].Share != .5 {
		t.Fatalf("largest circle: %+v", all.Circles[0])
	}
	year := a.InterestMaps["1y"]
	if year.TotalPosts != 2 || len(year.Circles) != 1 || year.Circles[0].Name != "产品" {
		t.Fatalf("1y interest map: %+v", year)
	}
	if a.DataCompleteness <= 0 || len(a.PersonaEvidence) == 0 || len(a.Insights) == 0 {
		t.Fatalf("archive insights incomplete: %+v", a)
	}
}

func TestFieldCoverage(t *testing.T) {
	valid := model.Post{ID: "1", CreatedAt: "2026-01-01"} // no interactions or topic required
	for _, tc := range []struct {
		name  string
		posts []model.Post
		want  int
	}{
		{"empty", nil, 0}, {"complete", []model.Post{valid}, 100},
		{"invalid time", []model.Post{valid, {ID: "2", CreatedAt: "invalid"}}, 75},
		{"missing id", []model.Post{{ID: " ", CreatedAt: "2026-01-01"}}, 50},
		{"no fields", []model.Post{{LikeCount: 100}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Build(model.Dataset{Posts: tc.posts}).DataCompleteness; got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestScanCoverageIndependentOfFields(t *testing.T) {
	for _, tc := range []struct {
		source    string
		end, want bool
	}{{"jike_private_api", true, true}, {"jike_private_api", false, false}, {"import", true, false}, {"demo", true, false}} {
		a := Build(model.Dataset{Source: tc.source, ScanReachedEnd: tc.end})
		if a.ScanReachedEnd != tc.want || a.DataCompleteness != 0 {
			t.Fatalf("unexpected result for %+v", tc)
		}
	}
}

func TestPersonaUsesActualCaptions(t *testing.T) {
	d := model.Dataset{}
	for i := 0; i < 10; i++ {
		p := model.Post{CreatedAt: "2024-02-01 12:00:00"}
		if i < 5 {
			p.Pictures = []model.Picture{{PicURL: "test"}}
		} else {
			p.Content = "一行字"
		}
		d.Posts = append(d.Posts, p)
	}
	if a := Build(d); a.Persona != "光影收藏家" {
		t.Fatal(a.Persona)
	}
	for i := 0; i < 4; i++ {
		d.Posts[i].Content = "海边"
	}
	if a := Build(d); a.Persona != "影像随笔家" || len(a.PersonaEvidence) != 1 || a.PersonaEvidence[0] != "带图动态中，80% 配了短句。" {
		t.Fatal(a.Persona, a.PersonaEvidence)
	}
	d.Posts = d.Posts[:1]
	if a := Build(d); a.Persona != "初露笔迹的即友" {
		t.Fatal(a.Persona)
	}
}

func TestWeightedPortraitSelection(t *testing.T) {
	fallback := portrait{title: "fallback"}
	one := portrait{title: "one", primary: .9, support: 0}
	two := portrait{title: "two", primary: .8, support: .6}
	if two.score() != 74 {
		t.Fatal(two.score())
	}
	for _, options := range [][]portrait{{one, two}, {two, one}} {
		if bestPortrait(options, fallback) != two {
			t.Fatal("secondary signal should outweigh ordering")
		}
	}
	if bestPortrait([]portrait{{primary: .6, support: .2}}, fallback) != fallback {
		t.Fatal("weak match")
	}
	x, y := portrait{title: "x", primary: 1}, portrait{title: "y", primary: 1}
	if bestPortrait([]portrait{x, y}, fallback) != bestPortrait([]portrait{y, x}, fallback) {
		t.Fatal("tie depends on order")
	}
}

func TestStrongestSignalWins(t *testing.T) {
	d := model.Dataset{}
	for i := 0; i < 10; i++ {
		p := model.Post{CreatedAt: time.Date(2024, 1, 1, 23, 30, 0, 0, time.Local).Format(time.RFC3339)}
		if i < 5 {
			p.Pictures = []model.Picture{{PicURL: "test"}}
			p.Content = "月色"
		}
		d.Posts = append(d.Posts, p)
	}
	if a := Build(d); a.Persona != "深夜随笔家" {
		t.Fatal(a.Persona)
	}
	for i := range d.Posts {
		d.Posts[i] = model.Post{CreatedAt: time.Date(2024, 1, 1, 12, 0, 0, 0, time.Local).Format(time.RFC3339)}
	}
	d.Posts[0].LikeCount = 100000
	if a := Build(d); a.Persona != "日常观察家" {
		t.Fatal(a.Persona)
	}
	for i := range d.Posts {
		d.Posts[i].LikeCount = 30
	}
	if a := Build(d); a.Persona != "共鸣制造者" {
		t.Fatal(a.Persona)
	}
}

func TestPersonaLocalTime(t *testing.T) {
	for stamp, want := range map[string]string{"2024-01-01": "日常观察家", "2024-01-01 23:00:00": "深夜随笔家", "2024-01-01T06:30:00": "清晨手记人"} {
		d := model.Dataset{Posts: make([]model.Post, 10)}
		for i := range d.Posts {
			d.Posts[i].CreatedAt = stamp
		}
		if a := Build(d); a.Persona != want {
			t.Fatalf("%s: got %s", stamp, a.Persona)
		}
	}
}
