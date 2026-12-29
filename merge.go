package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type mergePhase int

const (
	mergeChecking mergePhase = iota // asking GitHub for the current state
	mergeConfirm                    // waiting for the number to be typed
	mergeRunning                    // waiting for Touch ID and GitHub
	mergeDone                       // showing the outcome
)

type mergeState struct {
	phase  mergePhase
	repo   string
	number int
	fresh  *detail
	typed  string
	title  string // outcome headline
	lines  []string
}

type mergeCheckMsg struct {
	seq int
	d   *detail
	err error
}

type mergedMsg struct {
	state string // pull request state after the command, "" when unknown
	err   error
}

// viewNow reads a pull request from GitHub, never from the cache.
func viewNow(run runner, repo string, number int) (*detail, error) {
	out, err := run("pr", "view", itoa(number), "--repo", repo, "--json", detailFields)
	if err != nil {
		return nil, err
	}
	d := &detail{Repo: repo}
	if err := json.Unmarshal(out, d); err != nil {
		return nil, fmt.Errorf("read pull request: %w", err)
	}
	return d, nil
}

// blockers lists every reason not to merge. readSHA is the commit the user saw.
func blockers(d *detail, readSHA string) []string {
	var out []string
	if d.State != "OPEN" {
		out = append(out, "The pull request is "+strings.ToLower(d.State)+", not open.")
	}
	if d.IsDraft {
		out = append(out, "It is still a draft.")
	}
	switch d.Mergeable {
	case "MERGEABLE":
	case "CONFLICTING":
		out = append(out, "It has conflicts with "+d.Base+".")
	default:
		out = append(out, "GitHub has not finished checking for conflicts. Try again in a moment.")
	}
	switch d.ReviewDecision {
	case "CHANGES_REQUESTED":
		out = append(out, "A reviewer requested changes.")
	case "REVIEW_REQUIRED":
		out = append(out, "A required review is missing.")
	}
	if len(d.Checks) == 0 {
		out = append(out, "No checks have run.")
	}
	for _, c := range d.Checks {
		if result := c.result(); result != "pass" {
			out = append(out, fmt.Sprintf("Check %q is %s.", c.label(), map[string]string{"fail": "failing", "pending": "still running"}[result]))
		}
	}
	if readSHA == "" || d.HeadOID != readSHA {
		out = append(out, "The branch has commits you have not seen. Press esc twice, open it again and review.")
	}
	return out
}

func (m model) startMerge() (model, tea.Cmd) {
	m.seq++
	m.dBusy = false
	m.merge = &mergeState{phase: mergeChecking, repo: m.d.Repo, number: m.d.Number}
	run, seq, repo, number := m.run, m.seq, m.d.Repo, m.d.Number
	return m, func() tea.Msg {
		d, err := viewNow(run, repo, number)
		return mergeCheckMsg{seq, d, err}
	}
}

func (s mergeState) finish(title string, lines ...string) *mergeState {
	s.phase, s.title, s.lines = mergeDone, title, lines
	return &s
}

func (m model) checked(msg mergeCheckMsg) model {
	if m.merge == nil || msg.seq != m.seq {
		return m
	}
	if msg.err != nil {
		m.merge = m.merge.finish("Not merged: could not read the pull request", msg.err.Error())
		return m
	}
	if reasons := blockers(msg.d, m.readSHA); len(reasons) > 0 {
		m.merge = m.merge.finish("Not merged", reasons...)
		return m
	}
	next := *m.merge
	next.phase, next.fresh = mergeConfirm, msg.d
	m.merge = &next
	return m
}

// squash asks for a fingerprint and only then merges exactly the reviewed commit.
func (m model) squash() tea.Cmd {
	run, auth := m.run, m.auth
	repo, number, sha := m.merge.repo, m.merge.number, m.merge.fresh.HeadOID
	return func() tea.Msg {
		if err := auth(fmt.Sprintf("squash and merge %s #%d", repo, number)); err != nil {
			return mergedMsg{err: errors.New("Touch ID: " + err.Error())}
		}
		// Never --admin: the repository rules must still apply.
		if _, err := run("pr", "merge", itoa(number), "--repo", repo, "--squash", "--match-head-commit", sha); err != nil {
			return mergedMsg{err: err}
		}
		d, err := viewNow(run, repo, number)
		if err != nil {
			return mergedMsg{}
		}
		return mergedMsg{state: d.State}
	}
}

func (m model) merged(msg mergedMsg) model {
	if m.merge == nil {
		return m
	}
	switch {
	case msg.err != nil:
		m.merge = m.merge.finish("Not merged", msg.err.Error())
		return m
	case msg.state == "MERGED":
		m.merge = m.merge.finish("✓ Squashed and merged")
	default:
		// A merge queue accepts the command without merging yet.
		m.merge = m.merge.finish("Sent to GitHub, not merged yet", "It may be in a merge queue. Check the pull request.")
	}
	// The stored copies are now wrong.
	m.cache.remove(listFile(m.repo))
	m.cache.remove(detailFile(m.merge.repo, m.merge.number))
	m.listFetched = m.now().Add(-cacheTTL)
	return m
}

func (c cache) remove(name string) {
	if c.dir != "" {
		_ = os.Remove(filepath.Join(c.dir, name))
	}
}

func (m model) mergeKey(k string) (tea.Model, tea.Cmd) {
	s := *m.merge
	// A merge in flight cannot be cancelled, so only ctrl+c is honoured.
	if k == "ctrl+c" || (k == "q" && s.phase != mergeRunning) {
		return m, tea.Quit
	}
	switch s.phase {
	case mergeChecking:
		if k == "esc" {
			m.seq++
			m.merge = nil
		}
	case mergeConfirm:
		switch {
		case k == "esc":
			m.merge = nil
			return m, nil
		case k == "backspace":
			s.typed = s.typed[:max(len(s.typed)-1, 0)]
		case len(k) == 1 && k >= "0" && k <= "9" && len(s.typed) < 10:
			s.typed += k
		case k == "enter" && s.typed == itoa(s.number):
			s.phase = mergeRunning
			m.merge = &s
			return m, m.squash()
		}
		m.merge = &s
	case mergeDone:
		m.merge = nil
		// Stay on the pull request after a refusal, otherwise go to the list.
		if strings.HasPrefix(s.title, "Not merged") {
			return m, nil
		}
		m.d = nil
		return m.refreshList()
	}
	return m, nil
}

func mergeScreen(s *mergeState, width, height int) []string {
	head := []line{paint(fmt.Sprintf("Squash and merge  %s #%d", s.repo, s.number), bold)}
	var body []line
	footer := "esc cancel · q quit"
	add := func(l line) { body = append(body, l) }
	switch s.phase {
	case mergeChecking:
		add(text("Checking the current state on GitHub…"))
	case mergeConfirm:
		add(paint(s.fresh.Title, bold))
		add(text(fmt.Sprintf("%s ← %s · %s", s.fresh.Base, s.fresh.Head, count(len(s.fresh.Commits), "commit"))))
		add(nil)
		add(checkSummary(s.fresh.Checks))
		add(paint("✓ No conflicts with the base branch", green))
		add(nil)
		add(text(fmt.Sprintf("Type %d and press enter, then confirm with Touch ID:", s.number)))
		add(paint("> "+s.typed+"_", bold))
		footer = "enter confirm · esc cancel · q quit"
	case mergeRunning:
		add(text("Waiting for Touch ID and GitHub…"))
		footer = "please wait"
	default:
		add(paint(s.title, bold))
		add(nil)
		for _, reason := range s.lines {
			for _, l := range wrap(reason, width-4) {
				add(text(l))
			}
		}
		footer = "any key to continue · q quit"
	}
	lines, _ := frame(head, body, nil, footer, width, height, 0)
	return lines
}
