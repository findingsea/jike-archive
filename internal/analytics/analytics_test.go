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
