package main

import (
	"flag"
	"os"
	"strings"
	"testing"
	"time"
)

// The screens in testdata are the approved interface (see UI.md). Only run
// go test -run TestInterface -update after the owner agreed to the change.
var update = flag.Bool("update", false, "rewrite the approved screens")

func TestInterfaceDoesNotChange(t *testing.T) {
	at := now
	pr := func(number int, title, author string, draft bool, hours int) summary {
		p := summary{Number: number, Title: title, IsDraft: draft, Author: user{Login: author}, UpdatedAt: at.Add(-time.Duration(hours) * time.Hour)}
		p.Repository.NameWithOwner = "acme/api-service"
		return p
	}
	prs := []summary{
		pr(142, "Add rate limiter", "maya", false, 2),
		pr(141, "Return 404 for unknown accounts", "leo", false, 26),
		pr(139, "Login with one-time password", "you", true, 5),
	}
	d := &detail{Repo: "acme/api-service", Number: 142, Title: "Add rate limiter", State: "OPEN", Base: "master", Head: "feat/limiter",
		Author: user{Login: "maya"}, Body: "Limit each IP to 100 requests per minute. Over the limit, the API returns 429 with a Retry-After header.",
		Comments:     []remark{{Author: user{Login: "leo"}, Body: "Can staging use a different limit from production?", CreatedAt: at.Add(-time.Hour)}},
		LatestReview: []remark{{Author: user{Login: "leo"}, State: "APPROVED"}}, Requests: []user{{Login: "you"}},
		Checks:    []check{{Name: "lint", Conclusion: "SUCCESS"}, {Name: "test", Conclusion: "SUCCESS"}, {Name: "build", Conclusion: "SUCCESS"}},
		Assignees: []user{{Login: "you"}}, Additions: 84, Deletions: 12, ChangedFiles: 2, Mergeable: "MERGEABLE", ReviewDecision: "REVIEW_REQUIRED",
		Diff: "diff --git a/limiter.go b/limiter.go\n@@ -10,4 +10,6 @@\n func Allow(ip string) bool {\n-\treturn true\n+\tbucket := getBucket(ip)\n+\treturn bucket.Take(1)\n }\n",
	}
	for range 3 {
		d.Commits = append(d.Commits, struct {
			OID      string    `json:"oid"`
			Headline string    `json:"messageHeadline"`
			Date     time.Time `json:"committedDate"`
			Authors  []user    `json:"authors"`
		}{OID: "a1f9c02", Headline: "Add token bucket", Date: at.Add(-3 * time.Hour), Authors: []user{{Login: "maya"}}})
	}
	long := *d
	long.Title = "[inventory][ABC-3315] (feat): stock count email notifications"

	screens := map[string]func() []string{
		"list": func() []string {
			l, _ := listScreen("acme/api-service", prs, 0, 110, 200, 0, at, "updated just now")
			return l
		},
		"overview": func() []string { l, _ := detailScreen(d, 0, 110, 60, 0, at, "updated just now"); return l },
		"files":    func() []string { l, _ := detailScreen(d, 3, 110, 60, 0, at, "updated just now"); return l },
		"long-title": func() []string {
			l, _ := detailScreen(&long, 0, 110, 40, 0, at, "updated just now")
			return l
		},
		"merge": func() []string {
			return mergeScreen(&mergeState{phase: mergeConfirm, repo: "acme/api-service", number: 142, typed: "142", fresh: d}, 110, 40)
		},
	}
	for name, draw := range screens {
		got, path := strings.Join(draw(), "\n")+"\n", "testdata/"+name+".golden"
		if *update {
			if err := os.MkdirAll("testdata", 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("the %s screen changed. Read UI.md before touching %s.\nnow:\n%s", name, path, ansi.ReplaceAllString(got, ""))
		}
	}
}
