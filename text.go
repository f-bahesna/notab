package main

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/mattn/go-runewidth"
)

// ANSI colors.
const (
	plain    = ""
	bold     = "1"
	dim      = "2"
	red      = "31"
	green    = "32"
	yellow   = "33"
	cyan     = "36"
	selected = "1;7"
)

type span struct{ text, color string }

type line []span

func text(s string) line         { return line{{s, plain}} }
func paint(s, color string) line { return line{{s, color}} }
func join(parts ...line) (out line) {
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// clean removes control characters. Pull request content is written by other
// people, so it must never be able to send escape sequences to the terminal.
func clean(s string) string {
	s = strings.ReplaceAll(s, "\t", "    ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, s)
}

// clip returns a line of exactly width terminal columns, truncating with "…".
func clip(l line, width int) line {
	total := 0
	for _, s := range l {
		total += runewidth.StringWidth(clean(s.text))
	}
	room := width
	if total > width {
		room = width - 1
	}
	var out line
	used := 0
	for _, s := range l {
		t := clean(s.text)
		if runewidth.StringWidth(t) > room-used {
			t = runewidth.Truncate(t, room-used, "")
		}
		used += runewidth.StringWidth(t)
		out = append(out, span{t, s.color})
	}
	if total > width {
		out = append(out, span{"…", plain})
		used++
	}
	return append(out, span{strings.Repeat(" ", max(width-used, 0)), plain})
}

// fit renders a clipped line with its colors.
func fit(l line, width int) string {
	var b strings.Builder
	for _, s := range clip(l, width) {
		if s.color != plain && s.text != "" {
			s.text = "\x1b[" + s.color + "m" + s.text + "\x1b[0m"
		}
		b.WriteString(s.text)
	}
	return b.String()
}

// wrap splits text into lines of at most width columns, keeping paragraphs.
func wrap(s string, width int) []string {
	var out []string
	for _, paragraph := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		current := ""
		for _, word := range strings.Fields(clean(paragraph)) {
			for runewidth.StringWidth(word) > width {
				head := runewidth.Truncate(word, width, "")
				if head == "" {
					break
				}
				if current != "" {
					out, current = append(out, current), ""
				}
				out, word = append(out, head), word[len(head):]
			}
			switch {
			case current == "":
				current = word
			case runewidth.StringWidth(current)+1+runewidth.StringWidth(word) <= width:
				current += " " + word
			default:
				out, current = append(out, current), word
			}
		}
		out = append(out, current)
	}
	return out
}

func ago(t, now time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := now.Sub(t)
	n, unit := int(d.Hours()/24), "day"
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		n, unit = int(d.Minutes()), "minute"
	case d < 24*time.Hour:
		n, unit = int(d.Hours()), "hour"
	}
	return count(n, unit) + " ago"
}

func count(n int, unit string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, unit)
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// 3-row block letters.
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
	'-': {"  ", "▀▀", "  "}, ':': {"▄", "▄", " "}, ' ': {"  ", "  ", "  "},
}

// bigTitle draws the title in block letters, or as one bold line when it has
// characters without a glyph or does not fit.
func bigTitle(title string, width int) []line {
	fallback := []line{paint(title, bold)}
	var rows [3][]string
	for _, r := range strings.ToUpper(clean(title)) {
		glyph, ok := font[r]
		if !ok {
			return fallback
		}
		for i := range rows {
			rows[i] = append(rows[i], glyph[i])
		}
	}
	out := make([]line, 3)
	for i := range rows {
		row := strings.Join(rows[i], " ")
		if runewidth.StringWidth(row) > width {
			return fallback
		}
		out[i] = paint(row, bold)
	}
	return out
}
