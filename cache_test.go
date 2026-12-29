package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type counter struct {
	calls   int
	failing bool
	noDiff  bool
}

func (c *counter) run(args ...string) ([]byte, error) {
	c.calls++
	if c.failing || (c.noDiff && args[1] == "diff") {
		return nil, errors.New("offline")
	}
	return fakeRun(args...)
}

// open starts notab on the given cache at a moment in time.
func open(t *testing.T, gh *counter, store cache, at *time.Time) model {
	t.Helper()
	m := newModel(gh.run, store, testRepo)
	m.now = func() time.Time { return *at }
	if cmd := m.Init(); cmd != nil {
		next, _ := m.Update(cmd())
		m = next.(model)
	}
	return m
}

func TestCacheAvoidsRequests(t *testing.T) {
	store, gh, at := cache{filepath.Join(t.TempDir(), "notab")}, &counter{}, now
	press(t, open(t, gh, store, &at), "1")
	if gh.calls != 3 { // list, view, diff
		t.Fatalf("first run made %d calls", gh.calls)
	}

	at = now.Add(4 * time.Minute)
	gh.calls = 0
	m := press(t, open(t, gh, store, &at), "1", "4")
	contains(t, screen(t, m), "updated 4 minutes ago", "b.Take()")
	if gh.calls != 0 {
		t.Fatalf("fresh cache still made %d calls", gh.calls)
	}

	at = now.Add(6 * time.Minute)
	m = press(t, open(t, gh, store, &at), "1")
	contains(t, screen(t, m), "updated just now")
	if gh.calls != 3 {
		t.Fatalf("stale cache made %d calls", gh.calls)
	}

	info, err := os.Stat(filepath.Join(store.dir, listFile(testRepo)))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("list file: %v %v", info, err)
	}
	if dir, err := os.Stat(store.dir); err != nil || dir.Mode().Perm() != 0o700 {
		t.Errorf("cache dir: %v %v", dir, err)
	}
}

func TestStaleCopyShowsWhileRefreshingAndSurvivesFailure(t *testing.T) {
	store, gh, at := cache{t.TempDir()}, &counter{}, now
	press(t, open(t, gh, store, &at), "1")

	at = now.Add(time.Hour)
	gh.failing = true
	m := newModel(gh.run, store, testRepo)
	m.now = func() time.Time { return at }
	cmd := m.Init()
	contains(t, screen(t, m), "Add rate limiter", "updated 1 hour ago")
	next, _ := m.Update(cmd())
	m = next.(model)
	contains(t, screen(t, m), "Add rate limiter", "refresh failed: offline")

	m, cmd = m.openDetail("acme/api", 142)
	contains(t, screen(t, m), "master ← feat/limiter", "refreshing…")
	if m2, again := m.refreshDetail(); again != nil || !m2.dBusy {
		t.Error("second refresh started while one is running")
	}
	next, _ = m.Update(cmd())
	m = next.(model)
	contains(t, screen(t, m), "master ← feat/limiter", "refresh failed: offline")

	// Only the diff fails: keep the old one.
	gh.failing, gh.noDiff = false, true
	m = press(t, m, "r", "4")
	contains(t, screen(t, m), "b.Take()")

	// Leaving a stale list refreshes it.
	gh.calls = 0
	m = press(t, m, "esc")
	if gh.calls == 0 {
		t.Error("stale list was not refreshed")
	}
	if m, cmd = m.refreshList(); cmd == nil {
		t.Fatal("no refresh")
	}
	if _, again := m.refreshList(); again != nil {
		t.Error("second list refresh started while one is running")
	}
}

func TestNewerUpdateInListRefreshesDetail(t *testing.T) {
	store, gh, at := cache{t.TempDir()}, &counter{}, now
	m := press(t, open(t, gh, store, &at), "1", "esc")
	m.prs[0].UpdatedAt = m.prs[0].UpdatedAt.Add(time.Minute)
	gh.calls = 0
	press(t, m, "1")
	if gh.calls != 2 {
		t.Errorf("changed pull request made %d calls", gh.calls)
	}
}

func TestSelectionFollowsReorderedList(t *testing.T) {
	m := press(t, started(t, fakeRun), "j")
	reordered := []summary{m.prs[1], m.prs[0]}
	m = m.setList(listEntry{FetchedAt: now, PRs: reordered})
	if m.cursor != 0 {
		t.Errorf("cursor %d", m.cursor)
	}
}

func TestRetryAfterBrowserErrorOnList(t *testing.T) {
	m := started(t, fakeRun)
	m.err = "boom"
	if m = press(t, m, "r"); m.err != "" {
		t.Error("error not cleared")
	}
}

func TestBrokenCache(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, listFile(testRepo)), []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	var e listEntry
	if (cache{dir}).load(listFile(testRepo), &e) || (cache{}).load(listFile(testRepo), &e) {
		t.Error("broken or disabled cache was used")
	}
	// None of these may panic or leave files behind.
	(cache{}).save("a", 1)
	(cache{dir}).save("a", func() {})
	(cache{filepath.Join(dir, listFile(testRepo), "x")}).save("a", 1)
	ro := t.TempDir()
	if err := os.Chmod(ro, 0o500); err != nil {
		t.Fatal(err)
	}
	(cache{ro}).save("a", 1)
	if left, _ := os.ReadDir(ro); len(left) != 0 {
		t.Error("wrote into a read-only dir")
	}
	if got := defaultCache().dir; !strings.HasSuffix(got, "notab") {
		t.Errorf("dir %q", got)
	}
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	if defaultCache().dir != "" {
		t.Error("cache without a home directory")
	}
}

func TestEscapeDuringFirstLoadAndRetryOnDetail(t *testing.T) {
	gh := &counter{failing: true}
	m := newModel(gh.run, cache{}, testRepo)
	cmd := m.Init()
	m = press(t, m, "esc")
	next, _ := m.Update(cmd())
	m = next.(model)
	contains(t, screen(t, m), "Error:", "offline")
	gh.failing = false
	if m = press(t, m, "r"); len(m.prs) != 2 {
		t.Fatal("retry did not load the list")
	}
	m = press(t, m, "1")
	m.err = "boom"
	if m = press(t, m, "r"); m.err != "" || m.d == nil {
		t.Error("retry on detail")
	}
}
