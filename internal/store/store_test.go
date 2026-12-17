package store

import (
	"os"
	"path/filepath"
	"testing"

	"jike-insight/internal/model"
)

func TestPublicationRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := model.Publication{
		DisplayName:     "测试即友",
		Visibility:      "link",
		NoIndex:         true,
		VisibleSections: map[string]bool{"summary": true, "interests": true},
		VisibleCircles:  map[string]bool{"产品": true},
	}
	if err := s.SavePublication(want); err != nil {
		t.Fatal(err)
	}
	if !s.HasPublication() {
		t.Fatal("expected publication file")
	}
	got, err := s.LoadPublication()
	if err != nil {
		t.Fatal(err)
	}
	if got.DisplayName != want.DisplayName || !got.VisibleCircles["产品"] {
		t.Fatalf("got %+v", got)
	}
	if err := s.DeletePublication(); err != nil {
		t.Fatal(err)
	}
	if s.HasPublication() {
		t.Fatal("publication should be removed")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := model.TokenPair{AccessToken: "access-secret", RefreshToken: "refresh-secret"}
	if err := s.SaveTokens(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadTokens()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v", got)
	}
	ciphertext, err := os.ReadFile(filepath.Join(dir, "credentials.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if string(ciphertext) == "access-secret" {
		t.Fatal("credentials stored as plaintext")
	}
	if err := s.DeleteTokens(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadTokens(); err == nil {
		t.Fatal("expected missing token error")
	}
}

func TestCorruptedKeyFailsLoudly(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	// Corrupt the key file with a wrong length; saving must fail, not silently
	// regenerate a new key that would orphan existing credentials.
	if err := os.WriteFile(filepath.Join(dir, "local.key"), []byte("too-short"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadTokens(); err == nil {
		t.Fatal("expected corrupted key to return an error")
	}
	if err := s.SaveTokens(model.TokenPair{AccessToken: "a", RefreshToken: "b"}); err == nil {
		t.Fatal("expected corrupted key to block saving new tokens")
	}
}
