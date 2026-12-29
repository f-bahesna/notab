package main

import (
	"strings"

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

func diffLines(rows []diffRow, width int) []line {
	half := (width - 3) / 2
	rest := width - 3 - half
	out := []line{
		{{runewidth.FillRight("OLD", half) + " │ NEW", bold}},
		text(strings.Repeat("─", half) + "─┼─" + strings.Repeat("─", rest)),
	}
	for _, r := range rows {
		if r.header != "" {
			out = append(out, paint(r.header, cyan))
			continue
		}
		// Clean before measuring so tabs expand to the right width.
		old := runewidth.FillRight(runewidth.Truncate(clean(r.old), half, "…"), half)
		out = append(out, line{{old, diffColor(r.old)}, {" │ ", plain}, {r.new, diffColor(r.new)}})
	}
	return out
}
