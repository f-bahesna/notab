package main

import (
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
)

func TestSubject(t *testing.T) {
	for title, want := range map[string]string{
		"Add rate limiter": "Add rate limiter",
		"[inventory][ABC-12] (feat): stock count emails": "stock count emails",
		"[account] fix(auth)!: open role page":           "open role page",
		"docs: add the step":                             "add the step",
		"Login: show the error":                          "Login: show the error",
		"[wip]":                                          "[wip]",
	} {
		if got := subject(title); got != want {
			t.Errorf("subject(%q) = %q, want %q", title, got, want)
		}
	}
}

func TestSaysAll(t *testing.T) {
	for title, want := range map[string]bool{
		"Add rate limiter": true, "docs: add the step": false, "Fix héllo": false,
		"a very long title that cannot fit in one row of this narrow terminal at all": false,
	} {
		if got := saysAll(title, 116, 1); got != want {
			t.Errorf("saysAll(%q) = %v", title, got)
		}
	}
}

func TestBigTitleIsAlwaysBig(t *testing.T) {
	long := "open role page and warehouse customer lookups to their own permissions (part 2) [x] a_b/c #1 & \"q\" 'r' é🚀 ok?!"
	for _, width := range []int{56, 76, 116, 216} {
		for rows := 1; rows <= 2; rows++ {
			got := bigTitle(long, width, rows)
			if want := rows*3 + rows - 1; len(got) > want || len(got) < 3 {
				t.Fatalf("width %d rows %d: %d lines", width, rows, len(got))
			}
			for _, l := range got {
				for _, s := range l {
					if runewidth.StringWidth(s.text) > width {
						t.Errorf("width %d: %q is too wide", width, s.text)
					}
				}
			}
			if width < 216 && !strings.Contains(got[len(got)-1][0].text, "▀ ▀ ▀") {
				t.Errorf("width %d rows %d: cut title does not end in …", width, rows)
			}
		}
	}
	if len(bigTitle("supercalifragilisticexpialidocious", 40, 2)) != 7 {
		t.Error("a long word must be split")
	}
	if bigTitle("é🚀", 80, 2) != nil || bigTitle("abc", 80, 0) != nil {
		t.Error("nothing to draw must draw nothing")
	}
	for height, want := range map[int]int{50: 2, 34: 2, 33: 1, 24: 1, 23: 0} {
		if got := titleRows(height); got != want {
			t.Errorf("titleRows(%d) = %d", height, got)
		}
	}
}
