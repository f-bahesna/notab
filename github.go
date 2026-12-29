package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// runner executes the gh CLI and returns its standard output.
type runner func(args ...string) ([]byte, error)

func ghRun(args ...string) ([]byte, error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command("gh", args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, errors.New(msg)
		}
		return nil, err
	}
	return stdout.Bytes(), nil
}

type user struct {
	Login string `json:"login"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
}

func (u user) id() string {
	for _, v := range []string{u.Login, u.Slug, u.Name} {
		if v != "" {
			return v
		}
	}
	return "unknown"
}

type summary struct {
	Number     int    `json:"number"`
	Title      string `json:"title"`
	IsDraft    bool   `json:"isDraft"`
	Author     user   `json:"author"`
	Repository struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"repository"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type check struct {
	Name       string `json:"name"`
	Context    string `json:"context"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	State      string `json:"state"`
}

func (c check) label() string {
	if c.Name != "" {
		return c.Name
	}
	return c.Context
}

// result is "pass", "fail" or "pending".
func (c check) result() string {
	switch {
	case c.Conclusion == "SUCCESS" || c.Conclusion == "SKIPPED" || c.Conclusion == "NEUTRAL" || c.State == "SUCCESS":
		return "pass"
	case c.Conclusion != "" || c.State == "FAILURE" || c.State == "ERROR":
		return "fail"
	}
	return "pending"
}

type remark struct {
	Author      user      `json:"author"`
	Body        string    `json:"body"`
	State       string    `json:"state"`
	CreatedAt   time.Time `json:"createdAt"`
	SubmittedAt time.Time `json:"submittedAt"`
}

type detail struct {
	Number       int      `json:"number"`
	Title        string   `json:"title"`
	State        string   `json:"state"`
	IsDraft      bool     `json:"isDraft"`
	Base         string   `json:"baseRefName"`
	Head         string   `json:"headRefName"`
	HeadOID      string   `json:"headRefOid"`
	Author       user     `json:"author"`
	Body         string   `json:"body"`
	Comments     []remark `json:"comments"`
	Reviews      []remark `json:"reviews"`
	LatestReview []remark `json:"latestReviews"`
	Requests     []user   `json:"reviewRequests"`
	Commits      []struct {
		OID      string    `json:"oid"`
		Headline string    `json:"messageHeadline"`
		Date     time.Time `json:"committedDate"`
		Authors  []user    `json:"authors"`
	} `json:"commits"`
	Checks    []check `json:"statusCheckRollup"`
	Assignees []user  `json:"assignees"`
	Labels    []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Milestone *struct {
		Title string `json:"title"`
	} `json:"milestone"`
	Additions      int    `json:"additions"`
	Deletions      int    `json:"deletions"`
	ChangedFiles   int    `json:"changedFiles"`
	Mergeable      string `json:"mergeable"`
	ReviewDecision string `json:"reviewDecision"`
	URL            string `json:"url"`

	Repo    string `json:"-"`
	Diff    string `json:"-"`
	DiffErr error  `json:"-"`
	Bot     string `json:"-"` // name of the review bot that can be asked
}

const detailFields = "number,title,state,isDraft,baseRefName,headRefName,headRefOid,author,body,comments,reviews," +
	"latestReviews,reviewRequests,commits,statusCheckRollup,assignees,labels,milestone,additions," +
	"deletions,changedFiles,mergeable,reviewDecision,url"

// listAssigned returns the open pull requests of repo that are assigned to the logged in user.
func listAssigned(run runner, repo string) ([]summary, error) {
	out, err := run("search", "prs", "--repo", repo, "--state=open", "--assignee=@me", "--sort=updated", "--limit=100",
		"--json", "number,title,isDraft,author,repository,updatedAt")
	if err != nil {
		return nil, err
	}
	var prs []summary
	if err := json.Unmarshal(out, &prs); err != nil {
		return nil, fmt.Errorf("read pull request list: %w", err)
	}
	return prs, nil
}

// loadDetail fetches one pull request. A failed diff (for example one that is
// too large) is reported on the Files tab and does not fail the whole screen.
func loadDetail(run runner, repo string, number int) (*detail, error) {
	num := strconv.Itoa(number)
	out, err := run("pr", "view", num, "--repo", repo, "--json", detailFields)
	if err != nil {
		return nil, err
	}
	d := &detail{Repo: repo}
	if err := json.Unmarshal(out, d); err != nil {
		return nil, fmt.Errorf("read pull request: %w", err)
	}
	diff, err := run("pr", "diff", num, "--repo", repo)
	d.Diff, d.DiffErr = string(diff), err
	return d, nil
}
