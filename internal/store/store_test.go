package store

import (
	"os"
	"path/filepath"
	"testing"

	"jike-insight/internal/model"
)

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
