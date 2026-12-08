package github

import (
	"os"
	"strings"
	"testing"
	"time"

	"most-active-github-users-counter/net"
)

// LEDGER_LIVE=login,login go test ./github -run TestLedgerAddsUp
// checks against GitHub that the three rebase collections sum to one whole-window collection.
func TestLedgerAddsUp(t *testing.T) {
	logins := os.Getenv("LEDGER_LIVE")
	if logins == "" {
		t.Skip("set LEDGER_LIVE to logins to check against GitHub")
	}
	l := NewLedger(NewGithubClient(net.TokenAuth(os.Getenv("GITHUB_TOKEN"))), NewGovernor(40, 2))
	now := time.Now().UTC()
	x := MonthOf(now)
	for _, login := range strings.Split(logins, ",") {
		parts := l.Fetch([]string{login}, RebaseSpecs(x), true, now)[login]
		whole := l.Fetch([]string{login}, []Spec{{x - WindowMonths + 1, x}}, false, now)[login]
		if parts.Err != nil || whole.Err != nil {
			t.Fatalf("%s: %v %v", login, parts.Err, whole.Err)
		}
		var sum Bucket
		sum.ByRepo = map[string]int{}
		days := 0
		for _, b := range parts.Buckets {
			sum.Commits += b.Commits
			sum.PRs += b.PRs
			sum.Reviews += b.Reviews
			sum.Issues += b.Issues
			sum.Private += b.Private
			sum.Merged += b.Merged
			for _, d := range b.Days {
				days += d
			}
			for n, c := range b.ByRepo {
				sum.ByRepo[n] += c
			}
		}
		w := whole.Buckets[0]
		wdays := 0
		for _, d := range w.Days {
			wdays += d
		}
		t.Logf("%-18s commits %d/%d prs %d/%d reviews %d/%d issues %d/%d private %d/%d merged %d/%d calendar %d/%d repos %d/%d",
			login, sum.Commits, w.Commits, sum.PRs, w.PRs, sum.Reviews, w.Reviews, sum.Issues, w.Issues, sum.Private, w.Private, sum.Merged, w.Merged, days, wdays, len(sum.ByRepo), len(w.ByRepo))
		// which days differ, by date
		pd := map[string]int{}
		for _, b := range parts.Buckets {
			for i, d := range b.Days {
				pd[b.From.Start().AddDate(0, 0, i).Format("01-02")] += d
			}
		}
		shown := 0
		for i, d := range w.Days {
			k := w.From.Start().AddDate(0, 0, i).Format("01-02")
			if pd[k] != d && shown < 6 {
				t.Logf("  %s day %s: parts %d whole %d", login, k, pd[k], d)
				shown++
			}
		}
		if sum.Commits != w.Commits || sum.PRs != w.PRs || sum.Reviews != w.Reviews || sum.Issues != w.Issues || sum.Private != w.Private || days != wdays {
			t.Errorf("%s: parts don't add up to the whole", login)
		}
		for n, c := range w.ByRepo {
			if sum.ByRepo[n] != c {
				t.Errorf("%s: %s has %d in parts, %d whole", login, n, sum.ByRepo[n], c)
			}
		}
	}
}
