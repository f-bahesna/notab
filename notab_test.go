package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m")

var now = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

const testRepo = "acme/api"

const listJSON = `[{"number":142,"title":"Add rate limiter","author":{"login":"budi"},"repository":{"nameWithOwner":"acme/api"},"updatedAt":"2026-12-29T10:00:00Z"},
{"number":91,"title":"Perbarui navbar 🚀","isDraft":true,"author":{"login":"sari"},"repository":{"nameWithOwner":"acme/web"},"updatedAt":"2026-12-28T10:00:00Z"}]`

const viewJSON = `{"number":142,"title":"Add rate limiter","state":"OPEN","baseRefName":"master","headRefName":"feat/limiter","headRefOid":"abc123",
"author":{"login":"budi"},"body":"Limit requests.\r\n\r\nSee \u001b[2Jhere","comments":[{"author":{"login":"sari"},"body":"Config?","createdAt":"2026-12-29T11:00:00Z"}],
"reviews":[{"author":{"login":"sari"},"body":"LGTM","state":"APPROVED","submittedAt":"2026-12-29T11:30:00Z"},{"author":{"login":"x"},"body":"","state":"COMMENTED"}],
"latestReviews":[{"author":{"login":"sari"},"state":"APPROVED"},{"author":{"login":"a"},"state":"CHANGES_REQUESTED"},{"author":{"login":"b"},"state":"COMMENTED"}],
"reviewRequests":[{"slug":"core-team"}],"commits":[{"oid":"a1f9c02deadbeef","messageHeadline":"Add bucket","authors":[{"name":"Budi"}]},{"oid":"b","messageHeadline":"x","authors":[]}],
"statusCheckRollup":[{"name":"lint","conclusion":"SUCCESS"},{"context":"ci/build","state":"SUCCESS"}],
"assignees":[{"login":"budi"}],"labels":[{"name":"backend"}],"milestone":{"title":"v1.4"},
"additions":84,"deletions":12,"changedFiles":2,"mergeable":"MERGEABLE","reviewDecision":"APPROVED"}`

const diffText = "diff --git a/limiter.go b/limiter.go\nindex 1..2 100644\n--- a/limiter.go\n+++ b/limiter.go\n@@ -1,3 +1,4 @@\n func Allow() bool {\n-\treturn true\n+\tb := get()\n+\treturn b.Take()\n }\n\\ No newline at end of file\ndiff --git a/a.png b/a.png\nBinary files a/a.png and b/a.png differ\n"

const methodsJSON = `{"mergeCommitAllowed":true,"squashMergeAllowed":true,"rebaseMergeAllowed":true}`

func fakeRun(args ...string) ([]byte, error) {
	switch args[0] + " " + args[1] {
	case "search prs":
		return []byte(listJSON), nil
	case "repo view":
		return []byte(methodsJSON), nil
	case "pr view":
		return []byte(viewJSON), nil
	case "pr diff":
		return []byte(diffText), nil
	}
	return nil, errors.New("unexpected")
}

func press(t *testing.T, m model, keys ...string) model {
	t.Helper()
	special := map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEsc, "down": tea.KeyDown,
		"up": tea.KeyUp, "tab": tea.KeyTab, "pgdown": tea.KeyPgDown, "pgup": tea.KeyPgUp, "ctrl+c": tea.KeyCtrlC, " ": tea.KeySpace}
	for _, k := range keys {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		if code, ok := special[k]; ok {
			msg = tea.KeyMsg{Type: code}
		}
		next, cmd := m.Update(msg)
		m = next.(model)
		if cmd != nil && k != "q" && k != "ctrl+c" {
			next, _ = m.Update(cmd())
			m = next.(model)
		}
	}
	return m
}

func started(t *testing.T, run runner) model {
	t.Helper()
	m := newModel(run, cache{}, testRepo)
	m.now = func() time.Time { return now }
	next, _ := m.Update(m.Init()())
	return next.(model)
}

func screen(t *testing.T, m model) string {
	t.Helper()
	return ansi.ReplaceAllString(m.View(), "")
}

func contains(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in:\n%s", w, got)
		}
	}
}

func TestListThenDetailAndTabs(t *testing.T) {
	m := started(t, fakeRun)
	contains(t, screen(t, m), "2 open pull requests", "Add rate limiter", "acme/api #142", "2 hours ago", "[draft]", "1 day ago")

	m = press(t, m, "1")
	contains(t, screen(t, m), "master ← feat/limiter", "[1 Overview]", "Config?")
	m.height = 200
	contains(t, screen(t, m), "budi · description", "LGTM", "All checks have passed", "No conflicts",
		"Approved", "Reviewers", "core-team (pending)", "sari (approved)", "a (changes requested)", "[backend]", "v1.4")
	contains(t, screen(t, press(t, m, "2")), "a1f9c02 ", "Add bucket", "Budi", "unknown")
	contains(t, screen(t, press(t, m, "3")), "✓ lint", "✓ ci/build")
	if strings.Contains(screen(t, press(t, m, "3")), "[32m") {
		t.Error("color code shown as text")
	}
	files := screen(t, press(t, m, "4"))
	contains(t, files, "OLD", "NEW", "■ limiter.go", "return true", "b.Take()", "Binary file")
	if strings.Contains(files, "Reviewers") {
		t.Error("files tab must use the full width")
	}
	if strings.Contains(m.View(), "\x1b[2J") {
		t.Error("escape sequence from the description reached the terminal")
	}
	contains(t, screen(t, press(t, m, "esc")), "assigned to you")
}

func TestEveryRowHasTheSameWidth(t *testing.T) {
	m := started(t, fakeRun)
	for _, width := range []int{60, 80, 99, 100, 160, 220} {
		next, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 25})
		list := next.(model)
		screens := []model{list}
		for _, tab := range []string{"1", "2", "3", "4"} {
			screens = append(screens, press(t, list, "1", tab))
		}
		for i, s := range screens {
			rows := strings.Split(screen(t, s), "\n")
			if len(rows) > 25 {
				t.Errorf("width %d screen %d: %d rows", width, i, len(rows))
			}
			for _, r := range rows {
				if runewidth.StringWidth(r) != width {
					t.Errorf("width %d screen %d: row is %d: %q", width, i, runewidth.StringWidth(r), r)
				}
			}
		}
	}
}

func TestMovementAndScroll(t *testing.T) {
	m := started(t, fakeRun)
	m.height = 10
	m = press(t, m, "j", "down", "j")
	if m.cursor != 1 || m.listScroll == 0 {
		t.Fatalf("cursor %d scroll %d", m.cursor, m.listScroll)
	}
	contains(t, screen(t, m), "Perbarui navbar")
	m = press(t, m, "k", "up", "9")
	if m.cursor != 0 || m.d != nil {
		t.Fatalf("cursor %d, detail %v", m.cursor, m.d)
	}
	m = press(t, m, "enter", "j", "down", " ", "pgdown")
	if m.scroll == 0 {
		t.Fatal("did not scroll")
	}
	m = press(t, m, "pgup", "pgup", "pgup", "k", "up")
	if m.scroll != 0 {
		t.Fatalf("scroll %d", m.scroll)
	}
	if m = press(t, m, "r"); m.d == nil {
		t.Fatal("refresh lost the detail")
	}
	if m = press(t, m, "esc", "r"); len(m.prs) != 2 {
		t.Fatal("list refresh")
	}
}

func TestBrowserAndQuit(t *testing.T) {
	m := press(t, started(t, fakeRun), "1")
	var opened string
	m.open = func(repo string, n int) error { opened = repo + itoa(n); return nil }
	if press(t, m, "o"); opened != "acme/api142" {
		t.Errorf("opened %q", opened)
	}
	m.open = func(string, int) error { return errors.New("no browser") }
	contains(t, screen(t, press(t, m, "o")), "no browser")
	// The default opener goes through gh.
	if err := newModel(fakeRun, cache{}, testRepo).open("acme/api", 1); err != nil {
		t.Error(err)
	}
	for _, k := range []string{"q", "ctrl+c"} {
		_, cmd := m.key(k)
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("%s does not quit", k)
		}
	}
}

func TestErrorsAndStaleResponses(t *testing.T) {
	fail := func(...string) ([]byte, error) { return nil, errors.New("not logged in") }
	m := started(t, fail)
	contains(t, screen(t, m), "Error:", "not logged in")
	m = press(t, m, "x", "r")
	contains(t, screen(t, m), "not logged in")

	m = started(t, fakeRun)
	m, cmd := m.openDetail("acme/api", 142)
	contains(t, screen(t, m), "Loading acme/api #142")
	m = press(t, m, "esc")
	next, _ := m.Update(cmd())
	if next.(model).d != nil {
		t.Error("cancelled response was shown")
	}

	m.run = fail
	m = press(t, m, "1")
	contains(t, screen(t, m), "not logged in")
	m.d = &detail{Repo: "acme/api", Number: 1}
	contains(t, screen(t, press(t, m, "r")), "not logged in")

	bad := func(...string) ([]byte, error) { return []byte("nope"), nil }
	if _, err := listAssigned(bad, testRepo); err == nil {
		t.Error("bad list accepted")
	}
	if _, err := loadDetail(bad, "a/b", 1); err == nil {
		t.Error("bad detail accepted")
	}
	contains(t, screen(t, started(t, func(...string) ([]byte, error) { return []byte("[]"), nil })), "No open pull request")
}

func TestStatusVariants(t *testing.T) {
	d := &detail{Repo: "a/b", Title: "Fix: héllo (x)", State: "OPEN", IsDraft: true, Mergeable: "CONFLICTING",
		ReviewDecision: "CHANGES_REQUESTED", DiffErr: errors.New("diff too large"),
		Checks: []check{{Name: "test", Conclusion: "FAILURE"}, {Name: "e2e", Status: "IN_PROGRESS"}}}
	render := func(tab int) string {
		lines, _ := detailScreen(d, tab, 120, 100, 0, now, "")
		return ansi.ReplaceAllString(strings.Join(lines, "\n"), "")
	}
	contains(t, render(0), "● Draft", "Fix: héllo (x)", "No description", "1 check failed", "has conflicts", "Changes requested")
	contains(t, render(3), "diff too large")
	d.Checks, d.Mergeable, d.ReviewDecision, d.State = d.Checks[1:], "UNKNOWN", "REVIEW_REQUIRED", "MERGED"
	contains(t, render(0), "● MERGED", "1 check still running", "not known yet", "Review required")
	d.Checks = nil
	contains(t, render(2), "No checks reported")
}

func TestText(t *testing.T) {
	for want, at := range map[string]time.Time{"-": {}, "just now": now, "1 minute ago": now.Add(-time.Minute),
		"3 days ago": now.Add(-72 * time.Hour)} {
		if got := ago(at, now); got != want {
			t.Errorf("ago = %q, want %q", got, want)
		}
	}
	if got := wrap("abcdefghij kl", 4); strings.Join(got, "|") != "abcd|efgh|ij|kl" {
		t.Errorf("wrap = %q", got)
	}
	if got := wrap("ab cdefgh", 4); strings.Join(got, "|") != "ab|cdef|gh" {
		t.Errorf("wrap = %q", got)
	}
	if got := clean("a\x1b]0;x\a\tb\u202e"); got != "a]0;x    b" {
		t.Errorf("clean = %q", got)
	}
	if (user{}).id() != "unknown" {
		t.Error("id")
	}
}

func TestGhRun(t *testing.T) {
	dir := t.TempDir()
	script := "#!/bin/sh\ncase \"$1\" in ok) echo out;; msg) echo boom >&2; exit 1;; *) exit 1;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	if out, err := ghRun("ok"); err != nil || string(out) != "out\n" {
		t.Errorf("ok: %q %v", out, err)
	}
	if _, err := ghRun("msg"); err == nil || err.Error() != "boom" {
		t.Errorf("msg: %v", err)
	}
	if _, err := ghRun("silent"); err == nil {
		t.Error("silent failure accepted")
	}
}
