package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// reviewer is a review bot that is called by commenting on a pull request. It is
// configured on each machine, so no team or bot name lives in this repository.
type reviewer struct {
	Name    string `json:"name"`
	Repo    string `json:"repo"` // "owner/name" the bot works on
	Comment string `json:"comment"`
}

func configPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "notab", "config.json")
}

// reviewerFor reads the configuration and returns the bot of repo, or nil. A
// missing file is normal; a broken one is reported.
func reviewerFor(path, repo string) (*reviewer, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) || path == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var config struct {
		Reviewers []reviewer `json:"reviewers"`
	}
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, r := range config.Reviewers {
		if !strings.EqualFold(r.Repo, repo) {
			continue
		}
		if strings.TrimSpace(r.Name) == "" || strings.TrimSpace(r.Comment) == "" {
			return nil, fmt.Errorf("%s: the reviewer of %s needs a name and a comment", path, r.Repo)
		}
		return &r, nil
	}
	return nil, nil
}

type askPhase int

const (
	askConfirm askPhase = iota
	askSending
	askDone
)

type askState struct {
	phase  askPhase
	bot    reviewer
	repo   string
	number int
	err    error
}

type askedMsg struct{ err error }

func (m model) startAsk() model {
	m.ask = &askState{bot: *m.reviewer, repo: m.d.Repo, number: m.d.Number}
	return m
}

func (m model) sendAsk() tea.Cmd {
	run, s := m.run, *m.ask
	return func() tea.Msg {
		_, err := run("pr", "comment", itoa(s.number), "--repo", s.repo, "--body", s.bot.Comment)
		return askedMsg{err}
	}
}

func (m model) asked(msg askedMsg) model {
	if m.ask == nil {
		return m
	}
	next := *m.ask
	next.phase, next.err = askDone, msg.err
	m.ask = &next
	return m
}

func (m model) askKey(k string) (tea.Model, tea.Cmd) {
	s := *m.ask
	// A comment on its way cannot be called back, so only ctrl+c is honoured.
	if k == "ctrl+c" || (k == "q" && s.phase != askSending) {
		return m, tea.Quit
	}
	switch {
	case s.phase == askConfirm && k == "enter":
		s.phase = askSending
		m.ask = &s
		return m, m.sendAsk()
	case s.phase == askConfirm && k == "esc", s.phase == askDone:
		m.ask = nil
	}
	return m, nil
}

func askScreen(s *askState, width, height int) []string {
	head := []line{paint(fmt.Sprintf("Ask %s to review  %s #%d", s.bot.Name, s.repo, s.number), bold)}
	var body []line
	footer := "enter send · esc cancel · q quit"
	switch s.phase {
	case askConfirm:
		body = []line{text("This posts a comment as you, visible to everyone on the pull request:"), nil}
		for _, l := range wrap(s.bot.Comment, width-4) {
			body = append(body, paint(l, bold))
		}
	case askSending:
		body, footer = []line{text("Posting the comment…")}, "please wait"
	default:
		footer = "any key to continue · q quit"
		if s.err == nil {
			body = []line{paint("✓ Sent", green), nil, text("The review takes a few minutes. Press r on the pull request to see it.")}
			break
		}
		body = []line{paint("Not sent", red), nil}
		for _, l := range wrap(s.err.Error(), width-4) {
			body = append(body, text(l))
		}
	}
	lines, _ := frame(head, body, nil, footer, width, height, 0)
	return lines
}
