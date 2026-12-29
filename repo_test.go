package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

func TestParseRemote(t *testing.T) {
	resolve := func(h string) string {
		if h == "github-work" {
			return "github.com"
		}
		return h
	}
	for remote, want := range map[string]string{
		"git@github.com:acme/api.git":            "acme/api",
		"github-work:acme/api":                   "acme/api",
		"https://github.com/acme/api.git":        "acme/api",
		"https://user@github.com/acme/api/":      "acme/api",
		"ssh://git@ssh.github.com:443/acme/api":  "acme/api",
		"ssh://git@github-work/acme/my.repo.git": "acme/my.repo",
		"git@gitlab.com:acme/api.git":            "",
		"https://github.com.evil.test/acme/api":  "",
		"https://github.com/acme":                "",
		"https://github.com/a/b/c":               "",
		"/srv/git/api.git":                       "",
		"://bad":                                 "",
	} {
		got, err := parseRemote(remote, resolve)
		if got != want || (want == "") != errors.Is(err, errNotGitHub) {
			t.Errorf("%s = %q, %v", remote, got, err)
		}
	}
}

func TestCurrentRepo(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", args, out)
		}
	}
	if _, err := currentRepo(dir); !errors.Is(err, errNoRepo) {
		t.Errorf("plain folder: %v", err)
	}
	git("init", "-q")
	if _, err := currentRepo(dir); !errors.Is(err, errNoOrigin) {
		t.Errorf("no origin: %v", err)
	}
	git("remote", "add", "origin", "https://github.com/acme/api.git")
	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := currentRepo(sub); got != "acme/api" || err != nil {
		t.Errorf("subfolder: %q %v", got, err)
	}
}

func TestSSHHostName(t *testing.T) {
	if got := sshHostName("github.com"); got != "github.com" {
		t.Errorf("got %q", got)
	}
	t.Setenv("PATH", t.TempDir())
	if got := sshHostName("alias"); got != "alias" {
		t.Errorf("without ssh: %q", got)
	}
}

func TestListIsLimitedToTheRepository(t *testing.T) {
	var searched []string
	run := func(args ...string) ([]byte, error) {
		searched = args
		return []byte("[]"), nil
	}
	store := cache{t.TempDir()}
	a := newModel(run, store, "acme/a")
	next, _ := a.Update(a.Init()())
	i := slices.Index(searched, "--repo")
	if i < 0 || searched[i+1] != "acme/a" || !slices.Contains(searched, "--assignee=@me") {
		t.Fatalf("search %v", searched)
	}
	contains(t, screen(t, next.(model)), "notab  >  acme/a", "No open pull request in acme/a is assigned to you")
	// Project B must not see project A's stored list.
	if b := newModel(run, store, "acme/b"); b.loading == "" {
		t.Error("used another repository's list")
	}
}
