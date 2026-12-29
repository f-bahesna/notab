package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var bot = reviewer{Name: "ReviewBot", Repo: "acme/api", Comment: "@reviewbot review"}

func TestReviewerConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if r, err := reviewerFor(path, "acme/api"); r != nil || err != nil {
		t.Errorf("no file: %v %v", r, err)
	}
	if r, err := reviewerFor("", "acme/api"); r != nil || err != nil {
		t.Errorf("no home: %v %v", r, err)
	}
	write(`{"reviewers":[{"name":"ReviewBot","repo":"Acme/API","comment":"@reviewbot review"}]}`)
	if r, err := reviewerFor(path, "acme/api"); err != nil || r == nil || r.Comment != "@reviewbot review" {
		t.Errorf("match: %v %v", r, err)
	}
	if r, err := reviewerFor(path, "acme/web"); r != nil || err != nil {
		t.Errorf("other repo: %v %v", r, err)
	}
	write(`{"reviewers":[{"name":"ReviewBot","repo":"acme/api","comment":" "}]}`)
	if _, err := reviewerFor(path, "acme/api"); err == nil {
		t.Error("empty comment accepted")
	}
	write(`{`)
	if _, err := reviewerFor(path, "acme/api"); err == nil {
		t.Error("broken file accepted")
	}
	if _, err := reviewerFor(filepath.Dir(path), "acme/api"); err == nil {
		t.Error("unreadable file accepted")
	}

	t.Setenv("XDG_CONFIG_HOME", "/x")
	if got := configPath(); got != "/x/notab/config.json" {
		t.Errorf("path %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/h")
	if got := configPath(); got != "/h/.config/notab/config.json" {
		t.Errorf("path %q", got)
	}
	t.Setenv("HOME", "")
	if got := configPath(); got != "" {
		t.Errorf("path %q", got)
	}
}

func TestAskForReview(t *testing.T) {
	var comments [][]string
	var fail error
	run := func(args ...string) ([]byte, error) {
		if args[0] == "pr" && args[1] == "comment" {
			comments = append(comments, args)
			return nil, fail
		}
		return fakeRun(args...)
	}

	// Without a configured bot the key does nothing and is not offered.
	m := press(t, started(t, run), "1", "a")
	if m.ask != nil || strings.Contains(screen(t, m), "a ReviewBot") {
		t.Fatal("offered without configuration")
	}

	m = started(t, run)
	m.reviewer = &bot
	m = press(t, m, "1")
	contains(t, screen(t, m), "a ReviewBot · m squash merge")
	if files := press(t, m, "4", "a"); files.ask != nil || strings.Contains(screen(t, files), "ReviewBot") {
		t.Error("offered on Files changed")
	}

	m = press(t, m, "a")
	contains(t, screen(t, m), "Ask ReviewBot to review  acme/api #142", "@reviewbot review", "enter send")
	if press(t, m, "x", "esc").ask != nil || len(comments) != 0 {
		t.Fatal("esc must send nothing")
	}

	sent := press(t, m, "enter")
	contains(t, screen(t, sent), "✓ Sent")
	want := []string{"pr", "comment", "142", "--repo", "acme/api", "--body", "@reviewbot review"}
	if len(comments) != 1 || !slices.Equal(comments[0], want) {
		t.Fatalf("comments %v", comments)
	}
	if after := press(t, sent, "x"); after.ask != nil || after.d == nil {
		t.Error("should return to the pull request")
	}

	fail = errors.New("no permission")
	contains(t, screen(t, press(t, m, "enter")), "Not sent", "no permission")

	// While sending only ctrl+c works.
	sending, _ := m.askKey("enter")
	contains(t, screen(t, sending.(model)), "Posting the comment")
	for _, k := range []string{"q", "esc", "enter"} {
		if after, cmd := sending.(model).key(k); cmd != nil || after.(model).ask == nil {
			t.Errorf("%s interrupted sending", k)
		}
	}
	for _, c := range []model{m, sending.(model)} {
		if _, quit := c.key("ctrl+c"); quit == nil {
			t.Error("ctrl+c ignored")
		}
	}
	if (model{}).asked(askedMsg{}).ask != nil {
		t.Error("unexpected screen")
	}
}
