package main

import (
	"testing"
	"time"

	"jike-insight/internal/model"
)

// buildSnapshot must not leak the raw dataset, tokens, or any circle/section the
// owner did not explicitly publish, and must honor hideExactNumbers.
func TestBuildSnapshotPrivacy(t *testing.T) {
	now := time.Now().UTC()
	data := model.Dataset{
		Profile: model.Profile{Username: "secret_user", ScreenName: "秘密真名", Bio: "不公开的简介", FollowerCount: 999},
		Posts: []model.Post{
			{ID: "1", Content: "a", CreatedAt: now.Format(time.RFC3339), Topic: &model.Topic{Content: "可见圈"}, LikeCount: 10},
			{ID: "2", Content: "b", CreatedAt: now.Format(time.RFC3339), Topic: &model.Topic{Content: "隐藏圈"}, LikeCount: 20},
		},
		SyncedAt: now, Source: "test", Schema: 2,
	}
	pub := model.Publication{
		DisplayName:      "公开昵称",
		Bio:              "公开简介",
		Visibility:       "link",
		HideExactNumbers: true,
		VisibleSections:  map[string]bool{"interests": true},
		VisibleCircles:   map[string]bool{"可见圈": true},
		PublishedAt:      now,
	}
	snap := buildSnapshot(data, pub)

	if snap.DisplayName != "公开昵称" || snap.Bio != "公开简介" {
		t.Fatalf("display fields wrong: %+v", snap)
	}
	if snap.Persona != "" || snap.PersonaLine != "" {
		t.Fatalf("persona section should be hidden: %+v", snap)
	}
	if snap.PostCount != 0 || snap.ActiveDays != 0 || snap.YearsActive != 0 {
		t.Fatalf("exact numbers must be hidden: %+v", snap)
	}
	if len(snap.VisibleCircles) != 1 || snap.VisibleCircles[0].Name != "可见圈" {
		t.Fatalf("hidden circle leaked: %+v", snap.VisibleCircles)
	}
	if snap.VisibleCircles[0].Count != 0 {
		t.Fatalf("exact circle count must be hidden: %+v", snap.VisibleCircles[0])
	}
	// The raw profile must never appear anywhere in the snapshot JSON-ish fields.
	if snap.DisplayName == data.Profile.ScreenName {
		t.Fatalf("raw screen name leaked")
	}
}
