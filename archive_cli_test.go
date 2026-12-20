package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestArchiveSkillReadOnly(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "个人 档案")
	var output bytes.Buffer
	run := func(args ...string) error {
		output.Reset()
		return archiveCommand(append(args, "--data-dir", dir), &output)
	}
	if err := run("status"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("status created directory")
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	original := `{"profile":{"username":"private-name"},"source":"jike_private_api","scanReachedEnd":true,"posts":[{"id":"a","createdAt":"2025-03-01","content":"private-body","raw":{"n":9007199254740993}}]}`
	prior := fixtureBackup("old")
	for name, data := range map[string]string{"dataset.json": original, "dataset.previous.json": prior, "credentials.bin": "private-secret"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := run("status"); err != nil {
		t.Fatal(err)
	}
	var status map[string]any
	if json.Unmarshal(output.Bytes(), &status) != nil || status["hasPreviousBackup"] != true || status["scanReachedEnd"] != true || status["posts"] != float64(1) {
		t.Fatal(output.String())
	}
	if err := run("analyze"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "private-") || !strings.Contains(output.String(), `"postCount":1`) {
		t.Fatal("analysis should only return aggregates")
	}
	for name, want := range map[string]string{"current": original, "previous": prior} {
		dst := filepath.Join(root, name+".json")
		args := []string{"backup", "--out", dst}
		if name == "previous" {
			args = append(args, "--previous")
		}
		if err := run(args...); err != nil {
			t.Fatal(err)
		}
		if run(args...) == nil {
			t.Fatal("overwrote backup")
		}
		if got, err := os.ReadFile(dst); err != nil || string(got) != want {
			t.Fatal("backup changed bytes")
		}
	}
}
