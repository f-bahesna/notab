package main

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/mattn/go-runewidth"
)

func TestFilterDiff(t *testing.T) {
	rows := parseDiff(sampleDiff + "diff --git a/a.png b/a.png\nBinary files differ\n")
	for query, want := range map[string]struct {
		shown int
		has   string
	}{
		"": {3, "limiter.go"}, ".go": {2, "middleware.go"}, "MIDDLE": {1, "middleware.go"},
		"toomanyrequests": {1, "middleware.go"}, "getbucket": {1, "limiter.go"}, "zzz": {0, ""},
	} {
		got, shown, total := filterDiff(rows, query)
		var all strings.Builder
		for _, r := range got {
			all.WriteString(r.header + r.old + r.new + "\n")
		}
		if shown != want.shown || total != 3 || !strings.Contains(all.String(), want.has) {
			t.Errorf("%q: shown %d of %d\n%s", query, shown, total, all.String())
		}
	}
	two := parseDiff("diff --git a/x b/x\n@@ -1 +1 @@\n-one\n+two\n@@ -9 +9 @@\n-red\n+blue\n")
	got, _, _ := filterDiff(two, "blue")
	if len(got) != 3 || got[1].header != "@@ -9 +9 @@" {
		t.Errorf("only the matching hunk: %+v", got)
	}
	if _, shown, total := filterDiff(nil, "x"); shown+total != 0 {
		t.Error("empty diff")
	}
}

func TestMatchesAreMarkedAndNeverCutOff(t *testing.T) {
	long := strings.Repeat("x", 60) + "Needle" + strings.Repeat("y", 60)
	rows := parseDiff("diff --git a/needle.go b/needle.go\n@@ -1 +1 @@\n needle and NEEDLE\n-old\n+" + long + "\n")
	lines, hits := diffLines(rows, 70, "needle", 0)
	// The file name, two on the unchanged line (once, not per side) and one far
	// to the right of a long line.
	if len(hits) != 4 {
		t.Fatalf("hits %v", hits)
	}
	var marks, current strings.Builder
	for _, l := range lines {
		for _, s := range l {
			switch s.color {
			case matchColor:
				marks.WriteString(s.text)
			case currentColor:
				current.WriteString(s.text)
			}
		}
		if got := runewidth.StringWidth(ansi.ReplaceAllString(fit(l, 70), "")); got != 70 {
			t.Errorf("row is %d wide", got)
		}
	}
	if current.String() != "needle" || !strings.HasSuffix(marks.String(), "Needle") {
		t.Errorf("current %q marks %q", current.String(), marks.String())
	}
	if _, hits := diffLines(rows, 70, "", 0); hits != nil {
		t.Error("hits without a search")
	}
}

func TestFilterKeys(t *testing.T) {
	m := press(t, started(t, fakeRun), "1", "/")
	if m.find.typing {
		t.Fatal("filter opened outside Files changed")
	}
	m = press(t, m, "4", "n", "N")
	m.d.Diff = sampleDiff
	m = press(t, m, "/")
	// Letters that are commands elsewhere are text here.
	for _, k := range []string{"q", "m", "r", "1"} {
		m = press(t, m, k)
	}
	contains(t, screen(t, m), "/ qmr1▌", "0 of 2 files · 0 matches", "Nothing matches")
	m = press(t, m, "up")
	for range 6 {
		next, _ := m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
		m = next.(model)
	}
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("middle"), Paste: true})
	m = press(t, next.(model), " ")
	if m.find.query != "middle " {
		t.Fatalf("query %q", m.find.query)
	}
	next, _ = m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	m = press(t, next.(model), "enter")
	got := screen(t, m)
	contains(t, got, "/ middle", "1 of 2 files", "■ middleware.go")
	if strings.Contains(got, "■ limiter.go") || strings.Contains(got, "▌") {
		t.Error("filter not applied or still typing")
	}
	// The first esc clears, the second leaves.
	m = press(t, m, "esc")
	if m.d == nil || m.find.query != "" {
		t.Fatal("first esc should only clear the filter")
	}
	if press(t, m, "esc").d != nil {
		t.Error("second esc should return to the list")
	}
	if press(t, m, "/", "a", "esc").find != (findState{}) {
		t.Error("esc while typing should clear")
	}
	if _, cmd := press(t, m, "/").typeKey(tea.KeyMsg{Type: tea.KeyCtrlC}); cmd == nil {
		t.Error("ctrl+c ignored while typing")
	}
}

func TestJumpBetweenFiles(t *testing.T) {
	m := press(t, started(t, fakeRun), "1", "4")
	m.d.Diff, m.height = sampleDiff, 12
	first := press(t, m, "n")
	second := press(t, first, "n")
	if first.scroll == 0 || second.scroll <= first.scroll {
		t.Fatalf("n: %d then %d", first.scroll, second.scroll)
	}
	if back := press(t, second, "N"); back.scroll != first.scroll {
		t.Errorf("N: %d", back.scroll)
	}
}

func TestStepThroughMatches(t *testing.T) {
	m := press(t, started(t, fakeRun), "1", "4")
	m.d.Diff, m.height = sampleDiff, 14
	m = press(t, m, "n", "/", "r", "e", "t", "u", "r", "n", "enter")
	contains(t, screen(t, m), "3 matches · 1/3", "n/N match")
	first := m.scroll
	contains(t, screen(t, press(t, m, "N")), "3/3")
	m = press(t, m, "n", "n")
	contains(t, screen(t, m), "3/3")
	if m.scroll <= first {
		t.Errorf("did not scroll: %d then %d", first, m.scroll)
	}
	contains(t, screen(t, press(t, m, "n")), "1/3")
	// A search with no match keeps n harmless.
	m = press(t, m, "esc", "/", "z", "z", "enter", "n")
	contains(t, screen(t, m), "0 matches", "n/N match")
	contains(t, screen(t, press(t, m, "esc")), "n/N file")
	// One match reads in the singular.
	contains(t, screen(t, press(t, m, "esc", "/", "g", "e", "t", "B", "enter")), "1 match · 1/1")
}
