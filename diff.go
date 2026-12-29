package main

import (
	"strings"
	"unicode"

	"github.com/mattn/go-runewidth"
)

type diffRow struct {
	header   string // file or hunk header; old and new are empty
	old, new string // "" means no line on that side
}

// parseDiff turns a unified diff into side by side rows.
func parseDiff(diff string) []diffRow {
	var rows []diffRow
	var removed, added []string
	flush := func() {
		for i := 0; i < max(len(removed), len(added)); i++ {
			var r diffRow
			if i < len(removed) {
				r.old = removed[i]
			}
			if i < len(added) {
				r.new = added[i]
			}
			rows = append(rows, r)
		}
		removed, added = nil, nil
	}
	inHunk := false
	for _, l := range strings.Split(strings.TrimRight(diff, "\n"), "\n") {
		switch {
		case strings.HasPrefix(l, "diff --git "):
			flush()
			inHunk = false
			name := l[len("diff --git "):]
			if i := strings.LastIndex(name, " b/"); i >= 0 {
				name = name[i+3:]
			}
			rows = append(rows, diffRow{header: "■ " + name})
		case strings.HasPrefix(l, "@@"):
			flush()
			inHunk = true
			rows = append(rows, diffRow{header: l})
		case !inHunk:
			if strings.HasPrefix(l, "Binary files") {
				rows = append(rows, diffRow{header: "Binary file, not shown"})
			}
		case strings.HasPrefix(l, "-"):
			removed = append(removed, l)
		case strings.HasPrefix(l, "+"):
			added = append(added, l)
		case strings.HasPrefix(l, `\`):
		default:
			flush()
			rows = append(rows, diffRow{old: l, new: l})
		}
	}
	flush()
	return rows
}

func diffColor(s string) string {
	switch {
	case strings.HasPrefix(s, "-"):
		return red
	case strings.HasPrefix(s, "+"):
		return green
	}
	return plain
}

// Colors of search matches, see UI.md.
const (
	matchColor   = "30;43"
	currentColor = "1;30;46"
)

// occurrences returns where query starts in s, as rune positions. Case is ignored.
func occurrences(s, query []rune) (at []int) {
	if len(query) == 0 {
		return nil
	}
next:
	for i := 0; i+len(query) <= len(s); i++ {
		for j, q := range query {
			if unicode.ToLower(s[i+j]) != unicode.ToLower(q) {
				continue next
			}
		}
		at = append(at, i)
		i += len(query) - 1
	}
	return at
}

// marked splits s into one or more lines of at most width columns, with the
// matches highlighted. Match number first+n is the current one when it equals
// current. It returns the line on which each match starts.
func marked(s, query []rune, color string, width, first, current int) (lines []line, starts []int) {
	colors := make([]string, len(s))
	at := occurrences(s, query)
	for n, i := range at {
		c := matchColor
		if first+n == current {
			c = currentColor
		}
		for j := range query {
			colors[i+j] = c
		}
	}
	var l line
	used := 0
	for i, r := range s {
		w := runewidth.RuneWidth(r)
		if used+w > width && used > 0 {
			lines, l, used = append(lines, l), nil, 0
		}
		if len(at) > len(starts) && at[len(starts)] == i {
			starts = append(starts, len(lines))
		}
		c := colors[i]
		if c == "" {
			c = color
		}
		if n := len(l); n > 0 && l[n-1].color == c {
			l[n-1].text += string(r)
		} else {
			l = append(l, span{string(r), c})
		}
		used += w
	}
	return append(lines, l), starts
}

// diffLines draws the rows side by side. While searching, matches are
// highlighted and long lines wrap, so that no match is cut off. hits holds the
// line of every match, in reading order.
func diffLines(rows []diffRow, width int, query string, current int) (out []line, hits []int) {
	half := (width - 3) / 2
	rest := width - 3 - half
	out = []line{
		{{runewidth.FillRight("OLD", half) + " │ NEW", bold}},
		text(strings.Repeat("─", half) + "─┼─" + strings.Repeat("─", rest)),
	}
	q := []rune(query)
	// Cleaned first, so tabs have their real width.
	side := func(s, color string, width, first int) ([]line, []int) {
		if len(q) == 0 {
			return []line{{{runewidth.Truncate(clean(s), width, "…"), color}}}, nil
		}
		return marked([]rune(clean(s)), q, color, width, first, current)
	}
	at := func(l []line, i int) line {
		if i < len(l) {
			return l[i]
		}
		return nil
	}
	for _, r := range rows {
		if r.header != "" {
			// Only file names are searched, not the @@ lines.
			if len(q) == 0 || !strings.HasPrefix(r.header, fileMark) {
				out = append(out, paint(r.header, cyan))
				continue
			}
			name, starts := side(strings.TrimPrefix(r.header, fileMark), cyan, width-len([]rune(fileMark)), len(hits))
			for _, n := range starts {
				hits = append(hits, len(out)+n)
			}
			for i, l := range name {
				mark := "  "
				if i == 0 {
					mark = fileMark
				}
				out = append(out, join(paint(mark, cyan), l))
			}
			continue
		}
		old, oldStarts := side(r.old, diffColor(r.old), half, len(hits))
		if len(q) == 0 {
			// The column padding keeps the side's color, as in the approved screens.
			old[0][0].text = runewidth.FillRight(old[0][0].text, half)
		}
		for _, n := range oldStarts {
			hits = append(hits, len(out)+n)
		}
		// An unchanged line is on both sides but counts once.
		same := r.old == r.new
		first := len(hits)
		if same {
			first -= len(oldStarts)
		}
		added, newStarts := side(r.new, diffColor(r.new), rest, first)
		if !same {
			for _, n := range newStarts {
				hits = append(hits, len(out)+n)
			}
		}
		for i := range max(len(old), len(added)) {
			out = append(out, join(clip(at(old, i), half), text(" │ "), at(added, i)))
		}
	}
	return out, hits
}
