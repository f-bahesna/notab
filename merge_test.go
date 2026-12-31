package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// fakeGH records calls and plays one pull request. No test talks to GitHub.
type fakeGH struct {
	view       string
	after      string // state reported once merged
	mergeErr   error
	viewErr    error
	afterErr   error
	mergeCalls [][]string
	repo       string // merge settings, "" allows every method
	repoErr    error
}

func (f *fakeGH) run(args ...string) ([]byte, error) {
	if args[0] == "pr" && args[1] == "merge" {
		f.mergeCalls = append(f.mergeCalls, args)
		return nil, f.mergeErr
	}
	if args[0] == "repo" && args[1] == "view" && (f.repo != "" || f.repoErr != nil) {
		return []byte(f.repo), f.repoErr
	}
	if args[0] == "pr" && args[1] == "view" {
		if f.viewErr != nil {
			return nil, f.viewErr
		}
		if len(f.mergeCalls) > 0 {
			if f.afterErr != nil {
				return nil, f.afterErr
			}
			return []byte(strings.Replace(f.view, `"state":"OPEN"`, `"state":"`+f.after+`"`, 1)), nil
		}
		return []byte(f.view), nil
	}
	return fakeRun(args...)
}

// onDetail opens pull request 142 with a fingerprint reader that answers authErr.
func onDetail(t *testing.T, f *fakeGH, authErr error, asked *[]string) model {
	t.Helper()
	if f.view == "" {
		f.view = viewJSON
	}
	if f.after == "" {
		f.after = "MERGED"
	}
	m := started(t, f.run)
	m.auth = func(reason string) error {
		*asked = append(*asked, reason)
		return authErr
	}
	return press(t, m, "1")
}

func TestMergeNeedsNumberThenTouchID(t *testing.T) {
	f, asked := &fakeGH{}, []string{}
	m := press(t, onDetail(t, f, nil, &asked), "m")
	contains(t, screen(t, m), "Merge  acme/api #142", "master ← feat/limiter", "Type 142", "tab method")

	// A wrong or incomplete number does nothing.
	m = press(t, m, "1", "4", "enter", "3", "enter", "backspace", "backspace", "x")
	if len(asked) != 0 || len(f.mergeCalls) != 0 {
		t.Fatalf("merged without the right number: %v %v", asked, f.mergeCalls)
	}
	m = press(t, m, "4", "2", "enter")
	if !slices.Equal(asked, []string{"merge commit acme/api #142"}) {
		t.Fatalf("Touch ID asked %v", asked)
	}
	want := []string{"pr", "merge", "142", "--repo", "acme/api", "--merge", "--match-head-commit", "abc123"}
	if len(f.mergeCalls) != 1 || !slices.Equal(f.mergeCalls[0], want) {
		t.Fatalf("merge calls %v", f.mergeCalls)
	}
	contains(t, screen(t, m), "✓ Merged")
	if m = press(t, m, "x"); m.d != nil || m.merge != nil {
		t.Error("did not return to the list")
	}
}

func TestTabChoosesTheMergeMethod(t *testing.T) {
	for _, tc := range []struct {
		tabs       int
		flag, name string
		result     string
	}{
		{0, "--merge", "merge commit", "✓ Merged"},
		{1, "--squash", "squash and merge", "Squashed and merged"},
		{2, "--rebase", "rebase and merge", "Rebased and merged"},
		{3, "--merge", "merge commit", "✓ Merged"},
	} {
		f, asked := &fakeGH{}, []string{}
		m := press(t, onDetail(t, f, nil, &asked), "m")
		for range tc.tabs {
			m = press(t, m, "tab")
		}
		m = press(t, m, "1", "4", "2", "enter")
		if len(f.mergeCalls) != 1 || !slices.Contains(f.mergeCalls[0], tc.flag) {
			t.Fatalf("%d tabs: merge calls %v", tc.tabs, f.mergeCalls)
		}
		if !slices.Equal(asked, []string{tc.name + " acme/api #142"}) {
			t.Errorf("%d tabs: Touch ID asked %v", tc.tabs, asked)
		}
		contains(t, screen(t, m), tc.result)
	}
}

func TestOnlyAllowedMergeMethodsAreOffered(t *testing.T) {
	f, asked := &fakeGH{repo: `{"squashMergeAllowed":true}`}, []string{}
	m := press(t, onDetail(t, f, nil, &asked), "m")
	got := screen(t, m)
	contains(t, got, "squash and merge")
	for _, hidden := range []string{"merge commit", "rebase", "tab method"} {
		if strings.Contains(got, hidden) {
			t.Errorf("%q offered:\n%s", hidden, got)
		}
	}
	press(t, m, "tab", "1", "4", "2", "enter")
	if len(f.mergeCalls) != 1 || !slices.Contains(f.mergeCalls[0], "--squash") {
		t.Fatalf("merge calls %v", f.mergeCalls)
	}
}

func TestUnknownMergeMethodsMergeNothing(t *testing.T) {
	for want, f := range map[string]*fakeGH{
		"allows no merge method": {repo: `{}`},
		"read repository":        {repo: `nope`},
		"no access":              {repoErr: errors.New("no access")},
	} {
		asked := []string{}
		m := press(t, onDetail(t, f, nil, &asked), "m")
		contains(t, screen(t, m), "Not merged", want)
		press(t, m, "1", "4", "2", "enter")
		if len(asked)+len(f.mergeCalls) != 0 {
			t.Errorf("%s: went on to merge", want)
		}
	}
}

func TestRefusedFingerprintMergesNothing(t *testing.T) {
	f, asked := &fakeGH{}, []string{}
	m := press(t, onDetail(t, f, errors.New("canceled"), &asked), "m", "1", "4", "2", "enter")
	contains(t, screen(t, m), "Not merged", "Touch ID: canceled")
	if len(f.mergeCalls) != 0 {
		t.Fatalf("merge calls %v", f.mergeCalls)
	}
	if m = press(t, m, "x"); m.d == nil {
		t.Error("should stay on the pull request")
	}
}

func TestMergeOutcomes(t *testing.T) {
	for name, tc := range map[string]struct {
		f    fakeGH
		want string
	}{
		"rejected by GitHub": {fakeGH{mergeErr: errors.New("base branch policy")}, "base branch policy"},
		"merge queue":        {fakeGH{after: "OPEN"}, "not merged yet"},
		"state unknown":      {fakeGH{afterErr: errors.New("offline")}, "not merged yet"},
	} {
		asked := []string{}
		m := press(t, onDetail(t, &tc.f, nil, &asked), "m", "1", "4", "2", "enter")
		if got := screen(t, m); !strings.Contains(got, tc.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}

func TestBlockers(t *testing.T) {
	for want, change := range map[string][2]string{
		"is closed":             {`"state":"OPEN"`, `"state":"CLOSED"`},
		"still a draft":         {`"state":"OPEN"`, `"state":"OPEN","isDraft":true`},
		"conflicts with master": {`"MERGEABLE"`, `"CONFLICTING"`},
		"not finished checking": {`"MERGEABLE"`, `"UNKNOWN"`},
		"requested changes":     {`"reviewDecision":"APPROVED"`, `"reviewDecision":"CHANGES_REQUESTED"`},
		"review is missing":     {`"reviewDecision":"APPROVED"`, `"reviewDecision":"REVIEW_REQUIRED"`},
		`"lint" is failing`:     {`"conclusion":"SUCCESS"`, `"conclusion":"FAILURE"`},
		`"lint" is still`:       {`"conclusion":"SUCCESS"`, `"status":"IN_PROGRESS"`},
		"No checks have run":    {`"statusCheckRollup":[`, `"statusCheckRollup":[],"x":[`},
		"commits you have not":  {`"abc123"`, `"def456"`},
	} {
		f, asked := &fakeGH{}, []string{}
		m := onDetail(t, f, nil, &asked)
		f.view = strings.Replace(viewJSON, change[0], change[1], 1)
		m = press(t, m, "m")
		if m.merge == nil || m.merge.phase != mergeDone {
			t.Errorf("%s: not refused", want)
			continue
		}
		if got := strings.Join(m.merge.lines, " "); !strings.Contains(got, want) {
			t.Errorf("want %q, got %q", want, got)
		}
		press(t, m, "1", "4", "2", "enter")
		if len(asked)+len(f.mergeCalls) != 0 {
			t.Errorf("%s: went on to merge", want)
		}
	}
}

func TestMergeCancelErrorsAndKeys(t *testing.T) {
	f, asked := &fakeGH{}, []string{}
	m := onDetail(t, f, nil, &asked)

	// Cancel while checking: the late answer is ignored.
	waiting, cmd := m.startMerge()
	contains(t, screen(t, waiting), "Checking the current state")
	cancelled := press(t, waiting, "x", "esc")
	next, _ := cancelled.Update(cmd())
	if next.(model).merge != nil {
		t.Error("cancelled check came back")
	}
	if press(t, m, "m", "esc").merge != nil {
		t.Error("esc did not cancel the confirmation")
	}

	// While merging, only ctrl+c is honoured.
	confirm := press(t, m, "m", "1", "4", "2")
	running, _ := confirm.key("enter")
	contains(t, screen(t, running.(model)), "Waiting for Touch ID")
	for _, k := range []string{"q", "esc"} {
		if after, c := running.(model).key(k); c != nil || after.(model).merge == nil {
			t.Errorf("%s interrupted a merge", k)
		}
	}
	for _, c := range []model{confirm, running.(model)} {
		if _, quit := c.key("ctrl+c"); quit == nil {
			t.Error("ctrl+c ignored")
		}
	}
	if _, quit := confirm.key("q"); quit == nil {
		t.Error("q ignored while confirming")
	}

	f.viewErr = errors.New("offline")
	contains(t, screen(t, press(t, m, "m")), "could not read", "offline")
	bad := func(...string) ([]byte, error) { return []byte("nope"), nil }
	if _, err := viewNow(bad, "a/b", 1); err == nil {
		t.Error("bad answer accepted")
	}
	// A result arriving with no merge screen is ignored.
	if m.merged(mergedMsg{}).merge != nil {
		t.Error("unexpected merge screen")
	}
}

func TestCachedCopyWithoutHeadCommitIsRefreshed(t *testing.T) {
	store, gh, at := cache{t.TempDir()}, &counter{}, now
	press(t, open(t, gh, store, &at), "1")
	var e detailEntry
	store.load(detailFile("acme/api", 142), &e)
	e.Detail.HeadOID = ""
	store.save(detailFile("acme/api", 142), e)

	m := press(t, open(t, gh, store, &at), "1")
	if m.readSHA != "abc123" {
		t.Errorf("readSHA %q", m.readSHA)
	}
	m.merge = &mergeState{repo: "acme/api", number: 142, methods: mergeMethods}
	m = m.merged(mergedMsg{state: "MERGED"})
	if store.load(listFile(testRepo), &listEntry{}) || store.load(detailFile("acme/api", 142), &e) {
		t.Error("stale copies kept after merging")
	}
}
