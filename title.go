package main

import (
	"regexp"
	"strings"

	"github.com/mattn/go-runewidth"
)

// The size rules of the big title are part of UI.md. Change both together.
const (
	twoRowHeight = 34 // shortest terminal that gets two rows of big letters
	oneRowHeight = 24 // shortest terminal that gets one row; below it, none
)

// titlePrefix matches the parts of a title that are labels: leading [tags] and a
// "type:" or "(type):" marker.
var titlePrefix = regexp.MustCompile(`(?i)^\s*(?:\[[^\]]*\]\s*)*(?:(?:\([\w-]+\)|(?:feat|fix|docs|chore|ci|test|refactor|perf|build|style|revert)(?:\([^)]*\))?)!?\s*:\s*)?`)

// subject is the title without its labels, so the big letters say what changed.
func subject(title string) string {
	if rest := strings.TrimSpace(titlePrefix.ReplaceAllString(title, "")); rest != "" {
		return rest
	}
	return title
}

func titleRows(height int) int {
	switch {
	case height >= twoRowHeight:
		return 2
	case height >= oneRowHeight:
		return 1
	}
	return 0
}

// 3-row block letters. Characters without a glyph are left out.
var font = map[rune][3]string{
	'A': {"▄▀▄", "█▀█", "▀ ▀"}, 'B': {"█▀▄", "█▀▄", "▀▀ "}, 'C': {"▄▀▀", "█  ", " ▀▀"}, 'D': {"█▀▄", "█ █", "▀▀ "},
	'E': {"█▀▀", "█▀▀", "▀▀▀"}, 'F': {"█▀▀", "█▀▀", "▀  "}, 'G': {"▄▀▀", "█ █", " ▀▀"}, 'H': {"█ █", "█▀█", "▀ ▀"},
	'I': {"▀█▀", " █ ", "▀▀▀"}, 'J': {"  █", "▄ █", " ▀ "}, 'K': {"█ █", "█▀▄", "▀ ▀"}, 'L': {"█  ", "█  ", "▀▀▀"},
	'M': {"█▄█", "█ █", "▀ ▀"}, 'N': {"█▄ █", "█ ▀█", "▀  ▀"}, 'O': {"▄▀▄", "█ █", " ▀ "}, 'P': {"█▀▄", "█▀ ", "▀  "},
	'Q': {"▄▀▄", "█ █", " ▀█"}, 'R': {"█▀▄", "█▀▄", "▀ ▀"}, 'S': {"▄▀▀", " ▀▄", "▀▀ "}, 'T': {"▀█▀", " █ ", " ▀ "},
	'U': {"█ █", "█ █", " ▀ "}, 'V': {"█ █", "▀▄▀", " ▀ "}, 'W': {"█ █", "█▄█", "▀ ▀"}, 'X': {"▀▄▀", " █ ", "▀ ▀"},
	'Y': {"█ █", " █ ", " ▀ "}, 'Z': {"▀▀█", "▄▀ ", "▀▀▀"}, '0': {"█▀█", "█ █", "▀▀▀"}, '1': {"▄█ ", " █ ", "▀▀▀"},
	'2': {"▀▀█", "█▀▀", "▀▀▀"}, '3': {"▀▀█", " ▀█", "▀▀▀"}, '4': {"█ █", "▀▀█", "  ▀"}, '5': {"█▀▀", "▀▀█", "▀▀▀"},
	'6': {"█▀▀", "█▀█", "▀▀▀"}, '7': {"▀▀█", "  █", "  ▀"}, '8': {"█▀█", "█▀█", "▀▀▀"}, '9': {"█▀█", "▀▀█", "▀▀▀"},
	'-': {"  ", "▀▀", "  "}, ':': {"▄", "▄", " "}, '.': {" ", " ", "▀"}, ',': {" ", "▄", "▀"}, '\'': {"█", " ", " "},
	'"': {"█ █", "   ", "   "}, '!': {"█", "▀", "▀"}, '?': {"▀▀▄", " █ ", " ▀ "}, '(': {"▄▀", "█ ", " ▀"},
	')': {"▀▄", " █", "▀ "}, '[': {"█▀", "█ ", "▀▀"}, ']': {"▀█", " █", "▀▀"}, '/': {"  █", "▄▀ ", "▀  "},
	'_': {"   ", "   ", "▀▀▀"}, '+': {" ▄ ", "▀█▀", "   "}, '=': {"▄▄", "▄▄", "  "}, '#': {"▄█▄█▄", "▄█▄█▄", " ▀ ▀ "},
	'&': {"▄▀ ", "▄▀▄", "▀▀▄"}, '…': {"     ", "     ", "▀ ▀ ▀"},
}

const wordGap = "    "

// glyphs draws one word in block letters.
func glyphs(word []rune) (rows [3]string) {
	for n, r := range word {
		for i := range rows {
			if n > 0 {
				rows[i] += " "
			}
			rows[i] += font[r][i]
		}
	}
	return rows
}

func glyphWidth(word []rune) int { return runewidth.StringWidth(glyphs(word)[0]) }

// bigRows splits the title into rows of words that fit the width. A word wider
// than a whole row is split.
func bigRows(title string, width int) [][][]rune {
	var rows [][][]rune
	var row [][]rune
	used := 0
	for _, field := range strings.Fields(strings.ToUpper(clean(title))) {
		var word []rune
		for _, r := range field {
			if _, ok := font[r]; ok {
				word = append(word, r)
			}
		}
		for len(word) > 0 {
			part := word
			for len(part) > 1 && glyphWidth(part) > width {
				part = part[:len(part)-1]
			}
			need := glyphWidth(part)
			if used > 0 && used+len(wordGap)+need > width {
				rows, row, used = append(rows, row), nil, 0
				continue
			}
			if used > 0 {
				need += len(wordGap)
			}
			row, used = append(row, part), used+need
			word = word[len(part):]
		}
	}
	if row != nil {
		rows = append(rows, row)
	}
	return rows
}

// saysAll reports whether the big letters can carry the whole title: no label
// left out, no character without a glyph, and no more rows than allowed.
func saysAll(title string, width, maxRows int) bool {
	if subject(title) != title || len(bigRows(title, width)) > maxRows {
		return false
	}
	for _, r := range strings.ToUpper(clean(title)) {
		if _, ok := font[r]; !ok && r != ' ' {
			return false
		}
	}
	return true
}

// bigTitle draws at most maxRows rows of block letters, ending in "…" when the
// title is longer than that.
func bigTitle(title string, width, maxRows int) []line {
	rows := bigRows(title, width)
	if len(rows) > maxRows {
		rows = rows[:maxRows]
		if maxRows > 0 {
			last := rows[maxRows-1]
			dots := []rune{'…'}
			for len(last) > 0 && rowWidth(append(last[:len(last):len(last)], dots)) > width {
				last = last[:len(last)-1]
			}
			rows[maxRows-1] = append(last[:len(last):len(last)], dots)
		}
	}
	var out []line
	for n, row := range rows {
		if n > 0 {
			out = append(out, nil)
		}
		var text [3]string
		for w, word := range row {
			letters := glyphs(word)
			for i := range text {
				if w > 0 {
					text[i] += wordGap
				}
				text[i] += letters[i]
			}
		}
		for _, t := range text {
			out = append(out, paint(t, bold))
		}
	}
	return out
}

func rowWidth(row [][]rune) int {
	total := 0
	for i, word := range row {
		if i > 0 {
			total += len(wordGap)
		}
		total += glyphWidth(word)
	}
	return total
}
