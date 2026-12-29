package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// findState is the filter of the Files changed tab.
type findState struct {
	query  string
	typing bool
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
func matchingHunks(file []diffRow, text string) []diffRow {
	out := file[:1:1]
	var hunk []diffRow
	found := false
	flush := func() {
		if found {
			out = append(out, hunk...)
		}
		hunk, found = nil, false
	}
	for _, r := range file[1:] {
		if strings.HasPrefix(r.header, "@@") {
			flush()
		}
		hunk = append(hunk, r)
		if r.header == "" && (strings.Contains(strings.ToLower(r.old), text) || strings.Contains(strings.ToLower(r.new), text)) {
			found = true
		}
	}
	flush()
	if len(out) == 1 {
		return nil
	}
	return out
}

// filterDiff applies a query: "name" keeps files whose path contains it, and
// "?text" keeps the hunks that contain the text. Case is ignored.
func filterDiff(rows []diffRow, query string) (out []diffRow, shown, total int) {
	files := splitFiles(rows)
	text, inCode := strings.CutPrefix(strings.ToLower(query), "?")
	for _, file := range files {
		var keep []diffRow
		switch {
		case text == "":
			keep = file
		case inCode:
			keep = matchingHunks(file, text)
		case strings.Contains(strings.ToLower(strings.TrimPrefix(file[0].header, fileMark)), text):
			keep = file
		}
		if keep != nil {
			out, shown = append(out, keep...), shown+1
		}
	}
	return out, shown, len(files)
}

func findLine(find findState, shown, total int) line {
	cursor := ""
	if find.typing {
		cursor = "▌"
	}
	return line{{"/ " + find.query + cursor, bold}, {fmt.Sprintf("   %d of %s", shown, count(total, "file")), dim}}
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
	m.scroll = 0
	return m, nil
}

// jumpFile scrolls to the next (step 1) or previous (step -1) file header.
func (m model) jumpFile(step int) model {
	width := max(m.width, minWidth)
	rows, _, _ := filterDiff(parseDiff(m.d.Diff), m.find.query)
	const columnHeader = 2 // the OLD / NEW lines above the first row
	var starts []int
	for i, l := range diffLines(rows, width-4) {
		if i >= columnHeader && len(l) == 1 && strings.HasPrefix(l[0].text, fileMark) {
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
