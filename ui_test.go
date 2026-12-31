package main

import (
	"encoding/json"
	"flag"
	"os"
	"strings"
	"testing"
	"time"
)

// The screens in testdata are the approved interface (see UI.md). Only run
// go test -run TestInterface -update after the owner agreed to the change.
var update = flag.Bool("update", false, "rewrite the approved screens")

const sampleDiff = "diff --git a/limiter.go b/limiter.go\n@@ -10,4 +10,6 @@\n func Allow(ip string) bool {\n-\treturn true\n+\tbucket := getBucket(ip)\n+\treturn bucket.Take(1)\n }\ndiff --git a/middleware.go b/middleware.go\n@@ -21,3 +21,7 @@ func Limit(next http.Handler)\n-\tnext.ServeHTTP(w, r)\n+\tif !Allow(r.RemoteAddr) {\n+\t\tw.WriteHeader(http.StatusTooManyRequests)\n+\t\treturn\n+\t}\n+\tnext.ServeHTTP(w, r)\n"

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
	ago := func(hours int) string { return at.Add(-time.Duration(hours) * time.Hour).Format(time.RFC3339) }
	d := &detail{Repo: "acme/api-service", Diff: sampleDiff}
	if err := json.Unmarshal([]byte(`{"number":142,"title":"Add rate limiter","state":"OPEN","baseRefName":"master","headRefName":"feat/limiter",
"author":{"login":"maya"},"body":"Limit each IP to 100 requests per minute. Over the limit, the API returns 429 with a Retry-After header.",
"comments":[{"author":{"login":"leo"},"body":"Can staging use a different limit from production?","createdAt":"`+ago(1)+`"}],
"latestReviews":[{"author":{"login":"leo"},"state":"APPROVED"}],"reviewRequests":[{"login":"you"}],
"commits":[{"oid":"a1f9c02"},{"oid":"7bd4e11"},{"oid":"c093ab5"}],
"statusCheckRollup":[{"name":"lint","conclusion":"SUCCESS"},{"name":"test","conclusion":"SUCCESS"},{"name":"build","conclusion":"SUCCESS"}],
"assignees":[{"login":"you"}],"labels":[{"name":"backend"},{"name":"api"}],"milestone":{"title":"v1.4"},
"additions":84,"deletions":12,"changedFiles":2,"mergeable":"MERGEABLE","reviewDecision":"REVIEW_REQUIRED"}`), d); err != nil {
		t.Fatal(err)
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
		"files-filter": func() []string {
			l, _ := detailScreen(d, 3, 110, 60, 0, at, "updated just now", findState{query: "bucket", typing: true})
			return l
		},
		"ask-review": func() []string {
			return askScreen(&askState{bot: bot, repo: "acme/api-service", number: 142}, 110, 40)
		},
		"overview-reviewer": func() []string {
			with := *d
			with.Bot = bot.Name
			l, _ := detailScreen(&with, 0, 110, 60, 0, at, "updated just now")
			return l
		},
		"merge": func() []string {
			return mergeScreen(&mergeState{phase: mergeConfirm, repo: "acme/api-service", number: 142, typed: "142", fresh: d, methods: mergeMethods}, 110, 40)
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
