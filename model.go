package main

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const minWidth = 60

type listMsg struct {
	entry listEntry
	err   error
}

type detailMsg struct {
	seq   int
	entry detailEntry
	err   error
}

type model struct {
	run   runner
	auth  func(reason string) error // proves a person is at the keyboard
	cache cache
	repo  string // "owner/name" of the folder notab was started in
	open  func(repo string, number int) error
	now   func() time.Time

	width, height int

	prs         []summary
	listFetched time.Time // zero until a list was loaded
	listBusy    bool
	listErr     string // a failed background refresh
	cursor      int
	listScroll  int

	d            *detail
	dFetched     time.Time
	dBusy        bool
	dErr         string // a failed background refresh
	tab, scroll  int
	loading, err string // full screen states, used when there is nothing to show
	seq          int    // ignores responses of requests the user has left

	find    findState
	readSHA string // head commit first shown on this visit
	merge   *mergeState

	reviewer *reviewer // nil when this repository has none
	ask      *askState
}

func newModel(run runner, store cache, repo string) model {
	m := model{run: run, auth: touchID, cache: store, repo: repo, now: time.Now, width: 100, height: 30,
		open: func(repo string, number int) error {
			_, err := run("pr", "view", itoa(number), "--repo", repo, "--web")
			return err
		}}
	var e listEntry
	if store.load(listFile(repo), &e) {
		m.prs, m.listFetched = e.PRs, e.FetchedAt
	} else {
		m.loading = loadingList
	}
	return m
}

const loadingList = "Loading your pull requests…"

func (m model) stale(fetched time.Time) bool { return m.now().Sub(fetched) >= cacheTTL }

func (m model) fetchList() tea.Cmd {
	run, store, now, repo := m.run, m.cache, m.now, m.repo
	return func() tea.Msg {
		prs, err := listAssigned(run, repo)
		e := listEntry{FetchedAt: now(), PRs: prs}
		if err == nil {
			store.save(listFile(repo), e)
		}
		return listMsg{e, err}
	}
}

func (m model) refreshList() (model, tea.Cmd) {
	if m.listBusy {
		return m, nil
	}
	m.listBusy, m.listErr = true, ""
	return m, m.fetchList()
}

func (m model) updatedAt(repo string, number int) time.Time {
	for _, p := range m.prs {
		if p.Repository.NameWithOwner == repo && p.Number == number {
			return p.UpdatedAt
		}
	}
	return time.Time{}
}

func (m model) fetchDetail(repo string, number int) (model, tea.Cmd) {
	m.seq++
	run, store, now, seq, updated := m.run, m.cache, m.now, m.seq, m.updatedAt(repo, number)
	return m, func() tea.Msg {
		d, err := loadDetail(run, repo, number)
		if err != nil {
			return detailMsg{seq: seq, err: err}
		}
		e := detailEntry{FetchedAt: now(), UpdatedAt: updated, Repo: repo, Diff: d.Diff, Detail: *d}
		// A failed diff is not stored, so the next visit tries again.
		if d.DiffErr == nil {
			store.save(detailFile(repo, number), e)
		}
		return detailMsg{seq: seq, entry: e}
	}
}

func (m model) refreshDetail() (model, tea.Cmd) {
	if m.dBusy {
		return m, nil
	}
	m.dBusy, m.dErr = true, ""
	return m.fetchDetail(m.d.Repo, m.d.Number)
}

// openDetail shows the cached copy at once and refreshes it when it is old or
// the list says the pull request changed. Without a copy it waits for GitHub.
func (m model) openDetail(repo string, number int) (model, tea.Cmd) {
	m.tab, m.scroll, m.dErr, m.dBusy = 0, 0, "", false
	m.readSHA, m.find = "", findState{}
	var e detailEntry
	if !m.cache.load(detailFile(repo, number), &e) {
		m.loading, m.err = "Loading "+repo+" #"+itoa(number)+"…", ""
		return m.fetchDetail(repo, number)
	}
	m.d, m.dFetched = e.detail(), e.FetchedAt
	m.readSHA = m.d.HeadOID
	if m.d.HeadOID == "" || m.stale(e.FetchedAt) || m.updatedAt(repo, number).After(e.UpdatedAt) {
		return m.refreshDetail()
	}
	m.seq++
	return m, nil
}

func (e detailEntry) detail() *detail {
	d := e.Detail
	d.Repo, d.Diff = e.Repo, e.Diff
	return &d
}

func (m model) Init() tea.Cmd {
	if m.listFetched.IsZero() || m.stale(m.listFetched) {
		return m.fetchList()
	}
	return nil
}

func (m model) setList(e listEntry) model {
	var repo string
	var number int
	if m.cursor < len(m.prs) {
		repo, number = m.prs[m.cursor].Repository.NameWithOwner, m.prs[m.cursor].Number
	}
	m.prs, m.listFetched, m.listErr = e.PRs, e.FetchedAt, ""
	m.cursor = max(0, min(m.cursor, len(m.prs)-1))
	for i, p := range m.prs {
		if p.Repository.NameWithOwner == repo && p.Number == number {
			m.cursor = i
		}
	}
	return m
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case listMsg:
		m.listBusy = false
		if m.d == nil && m.loading == loadingList {
			m.loading = ""
		}
		switch {
		case msg.err == nil:
			m = m.setList(msg.entry)
		case m.listFetched.IsZero():
			m.err = errText(msg.err)
		default:
			m.listErr = errText(msg.err)
		}
	case detailMsg:
		if msg.seq != m.seq {
			return m, nil
		}
		m.loading, m.dBusy = "", false
		switch {
		case msg.err == nil:
			diff, diffErr := msg.entry.Diff, msg.entry.Detail.DiffErr
			// Keep the diff on screen when only its refresh failed.
			if diffErr != nil && m.d != nil && m.d.Diff != "" {
				diff, diffErr = m.d.Diff, nil
			}
			m.d, m.dFetched = msg.entry.detail(), msg.entry.FetchedAt
			m.d.Diff, m.d.DiffErr = diff, diffErr
			if m.readSHA == "" {
				m.readSHA = m.d.HeadOID
			}
		case m.d == nil:
			m.err = errText(msg.err)
		default:
			m.dErr = errText(msg.err)
		}
	case mergeCheckMsg:
		return m.checked(msg), nil
	case mergedMsg:
		return m.merged(msg), nil
	case askedMsg:
		return m.asked(msg), nil
	case tea.KeyMsg:
		if m.find.typing && m.merge == nil && m.loading == "" && m.err == "" {
			return m.typeKey(msg)
		}
		return m.key(msg.String())
	}
	return m, nil
}

func (m model) key(k string) (tea.Model, tea.Cmd) {
	if m.merge != nil {
		return m.mergeKey(k)
	}
	if m.ask != nil {
		return m.askKey(k)
	}
	switch k {
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	if m.loading != "" || m.err != "" {
		switch k {
		case "esc", "backspace":
			m.seq++
			m.loading, m.err = "", ""
		case "r":
			m.err = ""
			if m.d == nil && m.listFetched.IsZero() {
				m.loading = loadingList
				return m, m.fetchList()
			}
			if m.d == nil {
				return m.refreshList()
			}
			return m.refreshDetail()
		}
		return m, nil
	}
	if m.d == nil {
		return m.listKey(k)
	}
	return m.detailKey(k)
}

func (m model) listKey(k string) (tea.Model, tea.Cmd) {
	pick := -1
	switch {
	case k == "j" || k == "down":
		m.cursor = max(0, min(m.cursor+1, len(m.prs)-1))
	case k == "k" || k == "up":
		m.cursor = max(m.cursor-1, 0)
	case k == "enter":
		pick = m.cursor
	case len(k) == 1 && k >= "1" && k <= "9":
		pick = int(k[0] - '1')
	case k == "r":
		return m.refreshList()
	}
	_, m.listScroll = listScreen(m.repo, m.prs, m.cursor, m.width, m.height, m.listScroll, m.now(), "")
	if pick < 0 || pick >= len(m.prs) {
		return m, nil
	}
	m.cursor = pick
	return m.openDetail(m.prs[pick].Repository.NameWithOwner, m.prs[pick].Number)
}

func (m model) detailKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "/":
		if m.tab == filesTab {
			m.find.typing, m.scroll = true, 0
		}
		return m, nil
	case "n", "N":
		if m.tab == filesTab {
			step := 1
			if k == "N" {
				step = -1
			}
			m = m.jump(step)
		}
	case "esc", "backspace":
		// The first esc clears the filter, the next one leaves the pull request.
		if m.tab == filesTab && m.find.query != "" {
			m.find, m.scroll = findState{}, 0
			return m, nil
		}
		m.d = nil
		m.seq++
		m.dBusy = false
		if m.stale(m.listFetched) {
			return m.refreshList()
		}
		return m, nil
	case "1", "2", "3", "4":
		m.tab, m.scroll = int(k[0]-'1'), 0
	case "j", "down":
		m.scroll++
	case "k", "up":
		m.scroll--
	case " ", "pgdown":
		m.scroll += max(m.height/2, 1)
	case "pgup":
		m.scroll -= max(m.height/2, 1)
	case "r":
		return m.refreshDetail()
	case "m":
		return m.startMerge()
	case "a":
		if m.reviewer != nil && m.tab != filesTab {
			return m.startAsk(), nil
		}
	case "o":
		m.err = errText(m.open(m.d.Repo, m.d.Number))
	}
	_, m.scroll = detailScreen(m.d, m.tab, max(m.width, minWidth), m.height, m.scroll, m.now(), "", m.find)
	return m, nil
}

func (m model) View() string {
	width := max(m.width, minWidth)
	var lines []string
	switch {
	case m.ask != nil:
		lines = askScreen(m.ask, width, m.height)
	case m.merge != nil:
		lines = mergeScreen(m.merge, width, m.height)
	case m.err != "":
		lines = []string{fit(paint("Error:", red), width)}
		lines = append(lines, wrap(m.err, width)...)
		lines = append(lines, "", "r retry · esc back · q quit")
	case m.loading != "":
		lines = []string{m.loading, "", "esc cancel · q quit"}
	case m.d != nil:
		shown := *m.d
		if m.reviewer != nil {
			shown.Bot = m.reviewer.Name
		}
		lines, _ = detailScreen(&shown, m.tab, width, m.height, m.scroll, m.now(),
			freshness(m.dFetched, m.now(), m.dBusy, m.dErr), m.find)
	default:
		lines, _ = listScreen(m.repo, m.prs, m.cursor, width, m.height, m.listScroll, m.now(),
			freshness(m.listFetched, m.now(), m.listBusy, m.listErr))
	}
	return strings.Join(lines, "\n")
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// freshness tells the user how old the data on screen is.
func freshness(fetched, now time.Time, busy bool, failure string) string {
	s := "updated " + ago(fetched, now)
	switch {
	case busy:
		s += " · refreshing…"
	case failure != "":
		s += " · refresh failed: " + strings.Join(strings.Fields(failure), " ")
	}
	return s
}
