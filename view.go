package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/mattn/go-runewidth"
)

const (
	sidebarWidth    = 28
	sidebarMinTotal = 100
	maxComment      = 120
)

var tabNames = []string{"Overview", "Commits", "Checks", "Files changed"}

const filesTab = 3

// frame draws the boxed screen: head, a scrollable body with an optional
// sidebar, and a footer. It returns the scroll offset after clamping it.
func frame(head, body, side []line, footer string, width, height, scroll int) ([]string, int) {
	inner := width - 4
	sideW := 0
	if len(side) > 0 {
		sideW = sidebarWidth
	}
	mainW := inner
	if sideW > 0 {
		mainW = inner - sideW - 3
	}
	rule := func(left, mid, right string) string {
		s := left + strings.Repeat("─", mainW+2)
		if sideW > 0 {
			s += mid + strings.Repeat("─", sideW+2)
		}
		return s + right
	}
	out := []string{"╭" + strings.Repeat("─", width-2) + "╮"}
	for _, h := range head {
		out = append(out, "│ "+fit(h, inner)+" │")
	}
	out = append(out, rule("├", "┬", "┤"))

	total := max(len(body), len(side))
	room := max(height-len(out)-3, 1)
	scroll = max(0, min(scroll, total-room))
	at := func(l []line, i int) line {
		if i < len(l) {
			return l[i]
		}
		return nil
	}
	for i := scroll; i < min(total, scroll+room); i++ {
		row := "│ " + fit(at(body, i), mainW)
		if sideW > 0 {
			row += " │ " + fit(at(side, i), sideW)
		}
		out = append(out, row+" │")
	}
	return append(out, rule("├", "┴", "┤"), "│ "+fit(paint(footer, dim), inner)+" │",
		"╰"+strings.Repeat("─", width-2)+"╯"), scroll
}

func boxed(title string, content []line, width int) []line {
	title = runewidth.Truncate(clean(title), width-5, "…")
	out := []line{text("╭ " + title + " " + strings.Repeat("─", max(width-4-runewidth.StringWidth(title), 0)) + "╮")}
	for _, c := range content {
		out = append(out, join(text("│ "), clip(c, width-4), text(" │")))
	}
	return append(out, text("╰"+strings.Repeat("─", width-2)+"╯"))
}

func listScreen(repo string, prs []summary, cursor, width, height, scroll int, now time.Time, status string) ([]string, int) {
	head := []line{paint("notab  >  "+repo+"  >  Pull requests assigned to you", bold),
		join(text(count(len(prs), "open pull request")), paint("   "+status, dim))}
	var body []line
	for i, p := range prs {
		marker, color := "  ", plain
		if i == cursor {
			marker, color = "> ", selected
		}
		draft := ""
		if p.IsDraft {
			draft = "[draft] "
		}
		body = append(body,
			paint(fmt.Sprintf("%s%2d  %s%s", marker, i+1, draft, p.Title), color),
			paint(fmt.Sprintf("      %s #%d · %s · updated %s", p.Repository.NameWithOwner, p.Number,
				p.Author.id(), ago(p.UpdatedAt, now)), dim),
			nil)
	}
	if len(prs) == 0 {
		body = []line{text("No open pull request in " + repo + " is assigned to you.")}
	}
	// Keep the selected entry (3 rows) visible.
	room := max(height-len(head)-5, 1)
	scroll = min(scroll, cursor*3)
	scroll = max(scroll, cursor*3+2-room)
	return frame(head, body, nil, "1-9 open · j/k move · enter open · r refresh · q quit", width, height, scroll)
}

func detailScreen(d *detail, tab, width, height, scroll int, now time.Time, status string, find ...findState) ([]string, int) {
	var search findState
	if len(find) > 0 {
		search = find[0]
	}
	inner := width - 4
	var side []line
	// Files changed uses the full width; other tabs keep the sidebar.
	mainW := inner
	if width >= sidebarMinTotal && tab != filesTab {
		side = sidebar(d)
		mainW = inner - sidebarWidth - 3
	}

	state, color := "● Open", green
	switch {
	case d.State != "OPEN":
		state, color = "● "+d.State, red
	case d.IsDraft:
		state, color = "● Draft", yellow
	}
	head := []line{join(text(fmt.Sprintf("%s  >  Pull requests  >  #%d", d.Repo, d.Number)), paint("   "+status, dim))}
	if title := bigTitle(subject(d.Title), inner, titleRows(height)); len(title) > 0 {
		head = append(append(head, nil), title...)
	}
	// The full title follows only when the big letters do not say all of it.
	if !saysAll(d.Title, inner, titleRows(height)) {
		head = append(head, paint(d.Title, bold))
	}
	head = append(head, line{{state, color}, {"   " + d.Base + " ← " + d.Head, bold},
		{fmt.Sprintf("   %s · %s   ", d.Author.id(), count(len(d.Commits), "commit")), plain},
		{fmt.Sprintf("+%d", d.Additions), green}, {" ", plain}, {fmt.Sprintf("−%d", d.Deletions), red}})

	counts := []int{-1, len(d.Commits), len(d.Checks), d.ChangedFiles}
	var tabs line
	for i, name := range tabNames {
		label := fmt.Sprintf("%d %s", i+1, name)
		if counts[i] >= 0 {
			label += fmt.Sprintf(" %d", counts[i])
		}
		if i == tab {
			tabs = append(tabs, span{"[" + label + "]", selected}, span{"    ", plain})
		} else {
			tabs = append(tabs, span{" " + label + " ", plain}, span{"    ", plain})
		}
	}
	head = append(head, nil, tabs)

	var body []line
	switch tab {
	case 0:
		body = overview(d, mainW, now)
	case 1:
		body = commits(d, mainW, now)
	case 2:
		body = checks(d, mainW)
	default:
		if d.DiffErr != nil {
			body = []line{paint("Could not load the diff:", red), text(d.DiffErr.Error()), text("Press o to open it in the browser.")}
		} else {
			rows, shown, total := filterDiff(parseDiff(d.Diff), search.query)
			var hits []int
			body, hits = diffLines(rows, mainW, search.query, search.current)
			// Above the tabs' rule, so it stays visible while scrolling.
			if search.typing || search.query != "" {
				head = append(head, nil, findLine(search, shown, total, len(hits)))
				if shown == 0 {
					body = []line{text("Nothing matches. Press esc to clear the filter.")}
				}
			}
		}
	}
	keys := "m squash merge · 1-4 tabs · j/k scroll · space page · o browser · r refresh · esc list · q quit"
	if d.Bot != "" {
		// "space page" gives up its room so that "q quit" stays visible.
		keys = "a " + d.Bot + " · m squash merge · 1-4 tabs · j/k scroll · o browser · r refresh · esc list · q quit"
	}
	if tab == filesTab {
		jumps := "file"
		if search.query != "" {
			jumps = "match"
		}
		keys = "/ filter · n/N " + jumps + " · m squash merge · 1-4 tabs · j/k scroll · o browser · r refresh · esc list · q quit"
	}
	return frame(head, body, side, keys, width, height, scroll)
}

func overview(d *detail, width int, now time.Time) []line {
	var out []line
	add := func(title, body string) {
		if strings.TrimSpace(body) == "" {
			body = "No description."
		}
		var content []line
		for _, l := range wrap(body, min(width-4, maxComment)) {
			content = append(content, text(l))
		}
		out = append(append(out, boxed(title, content, width)...), nil)
	}
	add(d.Author.id()+" · description", d.Body)
	for _, c := range d.Comments {
		add(c.Author.id()+" · "+ago(c.CreatedAt, now), c.Body)
	}
	for _, r := range d.Reviews {
		if strings.TrimSpace(r.Body) != "" {
			add(r.Author.id()+" · "+reviewState(r.State)+" · "+ago(r.SubmittedAt, now), r.Body)
		}
	}

	status := []line{checkSummary(d.Checks)}
	switch d.Mergeable {
	case "MERGEABLE":
		status = append(status, paint("✓ No conflicts with the base branch", green))
	case "CONFLICTING":
		status = append(status, paint("✗ This branch has conflicts", red))
	default:
		status = append(status, paint("● Merge status is not known yet", yellow))
	}
	switch d.ReviewDecision {
	case "APPROVED":
		status = append(status, paint("✓ Approved", green))
	case "CHANGES_REQUESTED":
		status = append(status, paint("✗ Changes requested", red))
	case "REVIEW_REQUIRED":
		status = append(status, paint("● Review required", yellow))
	}
	return append(out, boxed("Status", status, width)...)
}

func checkSummary(checks []check) line {
	results := map[string]int{}
	for _, c := range checks {
		results[c.result()]++
	}
	switch {
	case len(checks) == 0:
		return text("No checks reported")
	case results["fail"] > 0:
		return paint("✗ "+count(results["fail"], "check")+" failed", red)
	case results["pending"] > 0:
		return paint("● "+count(results["pending"], "check")+" still running", yellow)
	}
	return paint("✓ All checks have passed", green)
}

func commits(d *detail, width int, now time.Time) []line {
	var out []line
	for _, c := range d.Commits {
		author := "unknown"
		if len(c.Authors) > 0 {
			author = c.Authors[0].id()
		}
		short := c.OID[:min(len(c.OID), 7)]
		out = append(out, boxed(short, []line{text(c.Headline), paint(author+" · "+ago(c.Date, now), dim)}, width)...)
	}
	return out
}

func checks(d *detail, width int) []line {
	content := []line{checkSummary(d.Checks), nil}
	marks := map[string]span{"pass": {"✓ ", green}, "fail": {"✗ ", red}, "pending": {"● ", yellow}}
	for _, c := range d.Checks {
		content = append(content, line{marks[c.result()], {c.label(), plain}})
	}
	return boxed("Checks", content, width)
}

func reviewState(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "_", " "))
}

func sidebar(d *detail) []line {
	var out []line
	section := func(title string, items []line) {
		if len(items) == 0 {
			items = []line{text("  -")}
		}
		out = append(append(append(out, paint(title, bold)), items...), nil)
	}
	var reviewers, assignees, labels []line
	for _, u := range d.Requests {
		reviewers = append(reviewers, join(paint("● ", yellow), text(u.id()+" (pending)")))
	}
	for _, r := range d.LatestReview {
		mark := paint("● ", yellow)
		switch r.State {
		case "APPROVED":
			mark = paint("✓ ", green)
		case "CHANGES_REQUESTED":
			mark = paint("✗ ", red)
		}
		reviewers = append(reviewers, join(mark, text(r.Author.id()+" ("+reviewState(r.State)+")")))
	}
	for _, u := range d.Assignees {
		assignees = append(assignees, text("  "+u.id()))
	}
	for _, l := range d.Labels {
		labels = append(labels, text("  ["+l.Name+"]"))
	}
	var milestone []line
	if d.Milestone != nil {
		milestone = []line{text("  " + d.Milestone.Title)}
	}
	section("Reviewers", reviewers)
	section("Assignees", assignees)
	section("Labels", labels)
	section("Milestone", milestone)
	return out
}
