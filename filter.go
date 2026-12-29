package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// findState is the filter of the Files changed tab.
type findState struct {
	query   string
	typing  bool
	current int // which match n and N are on, from 0
}

const fileMark = "■ " // starts the header row of a file, see parseDiff

// splitFiles groups diff rows by file, header first.
func splitFiles(rows []diffRow) (files [][]diffRow) {
	for _, r := range rows {
		if strings.HasPrefix(r.header, fileMark) || len(files) == 0 {
			files = append(files, nil)
		}
		files[len(files)-1] = append(files[len(files)-1], r)
	}
	return files
}

// matchingHunks keeps the hunks of one file that contain the text. It returns nil
// when none does.
func matchingHunks(file []diffRow, query []rune) []diffRow {
	out := file[:1:1]
	var hunk []diffRow
	found := false
	flush := func() {
		if found {
			out = append(out, hunk...)
		}
		hunk, found = nil, false
	}
	has := func(s string) bool { return len(occurrences([]rune(clean(s)), query)) > 0 }
	for _, r := range file[1:] {
		if strings.HasPrefix(r.header, "@@") {
			flush()
		}
		hunk = append(hunk, r)
		if r.header == "" && (has(r.old) || has(r.new)) {
			found = true
		}
	}
	flush()
	if len(out) == 1 {
		return nil
	}
	return out
}

// filterDiff searches file paths and code at once. A file whose path matches is
// kept whole, otherwise only its hunks that match. Case is ignored.
func filterDiff(rows []diffRow, query string) (out []diffRow, shown, total int) {
	files := splitFiles(rows)
	q := []rune(query)
	for _, file := range files {
		keep := file
		if len(q) > 0 && len(occurrences([]rune(strings.TrimPrefix(file[0].header, fileMark)), q)) == 0 {
			keep = matchingHunks(file, q)
		}
		if keep != nil {
			out, shown = append(out, keep...), shown+1
		}
	}
	return out, shown, len(files)
}

func findLine(find findState, shown, total, matches int) line {
	cursor := ""
	if find.typing {
		cursor = "▌"
	}
	info := fmt.Sprintf("   %d of %s", shown, count(total, "file"))
	if find.query != "" {
		word := "matches"
		if matches == 1 {
			word = "match"
		}
		info += fmt.Sprintf(" · %d %s", matches, word)
		if matches > 0 {
			info += fmt.Sprintf(" · %d/%d", find.current+1, matches)
		}
	}
	return line{{"/ " + find.query + cursor, bold}, {info, dim}}
}

// searchLines draws the filtered diff at the current terminal width.
func (m model) searchLines() ([]line, []int) {
	rows, _, _ := filterDiff(parseDiff(m.d.Diff), m.find.query)
	return diffLines(rows, max(m.width, minWidth)-4, m.find.query, m.find.current)
}

// showMatch scrolls so that the current match is near the top.
func (m model) showMatch() model {
	const above = 2 // lines of context kept above the match
	m.scroll = 0
	if _, hits := m.searchLines(); m.find.current < len(hits) {
		m.scroll = max(hits[m.find.current]-above, 0)
	}
	return m
}

// typeKey edits the query while the user is typing it.
func (m model) typeKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.Type {
	case tea.KeyCtrlC:
		return m, tea.Quit
	case tea.KeyEsc:
		m.find = findState{}
	case tea.KeyEnter:
		m.find.typing = false
	case tea.KeyBackspace:
		if r := []rune(m.find.query); len(r) > 0 {
			m.find.query = string(r[:len(r)-1])
		}
	case tea.KeyRunes:
		m.find.query += clean(string(k.Runes))
	case tea.KeySpace:
		m.find.query += " "
	default:
		return m, nil
	}
	if k.Type != tea.KeyEnter {
		m.find.current = 0
		if m.d != nil && m.find.query != "" {
			return m.showMatch(), nil
		}
		m.scroll = 0
	}
	return m, nil
}

// jump moves to the next (step 1) or previous (step -1) match while searching,
// and to the next or previous file otherwise.
func (m model) jump(step int) model {
	lines, hits := m.searchLines()
	if m.find.query != "" {
		if len(hits) == 0 {
			return m
		}
		m.find.current = (m.find.current + step + len(hits)) % len(hits)
		return m.showMatch()
	}
	const columnHeader = 2 // the OLD / NEW lines above the first row
	var starts []int
	for i := columnHeader; i < len(lines); i++ {
		if len(lines[i]) == 1 && strings.HasPrefix(lines[i][0].text, fileMark) {
			starts = append(starts, i)
		}
	}
	for n := range starts {
		at := starts[n]
		if step < 0 {
			at = starts[len(starts)-1-n]
		}
		if (step > 0 && at > m.scroll) || (step < 0 && at < m.scroll) {
			m.scroll = at
			break
		}
	}
	return m
}
