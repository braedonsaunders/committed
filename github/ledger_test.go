package github

import (
	"math"
	"testing"
	"time"
)

func TestMonthMath(t *testing.T) {
	m := MonthOf(time.Date(2026, 12, 8, 15, 0, 0, 0, time.UTC))
	if m.String() != "2026-12" || (m+1).String() != "2027-01" || (m-11).String() != "2026-01" {
		t.Fatalf("month math: %v %v %v", m, m+1, m-11)
	}
	if !(m + 1).Start().Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatal("start of next month")
	}
}

func bucket(from, to Month, days int, commits int, repo string) Bucket {
	d := make([]int, days)
	for i := range d {
		d[i] = 1
	}
	return Bucket{From: from, To: to, Upto: (to + 1).Start(), Commits: commits, MergedOK: true, Days: d, ByRepo: map[string]int{repo: commits}}
}

func TestCoverTilesTheWindow(t *testing.T) {
	x := MonthOf(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	specs := RebaseSpecs(x)
	if len(specs) != 2 || specs[0] != (Spec{x - 11, x - 1}) || specs[1] != (Spec{x, x}) {
		t.Fatalf("rebase specs %v", specs)
	}
	r := &Record{Buckets: []Bucket{bucket(x-11, x-1, 334, 10, "a/a"), bucket(x, x, 8, 100, "a/b")}}
	if c := r.Cover(x); len(c) != 2 {
		t.Fatalf("this month: %d buckets", len(c))
	}
	if r.Cover(x+1) != nil {
		t.Fatal("next month needs a rebase")
	}
	// the three-piece layout from before still serves
	r3 := &Record{Buckets: []Bucket{bucket(x-11, x-11, 31, 1, "a/a"), bucket(x-10, x-1, 300, 10, "a/a"), bucket(x, x, 8, 100, "a/b"), bucket(x+1, x+1, 3, 5, "a/c")}}
	if c := r3.Cover(x + 1); len(c) != 3 || c[0].From != x-10 {
		t.Fatalf("next month from three pieces: %+v", c)
	}
}

func TestProfileSumsBuckets(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	x := MonthOf(now)
	r := &Record{
		Login: "me",
		Repos: map[string]RepoMeta{"a/a": {Stars: 10, Lang: "Go"}, "a/b": {Stars: 5}},
		Buckets: []Bucket{
			bucket(x-11, x-11, 31, 1, "a/a"),
			bucket(x-10, x-1, 303, 10, "a/a"),
			bucket(x, x, 8, 100, "a/b"),
		},
	}
	p, ok := r.Profile(x, now)
	if !ok {
		t.Fatal("not covered")
	}
	if p.Commits != 111 || p.Reach != 15 || p.TopRepos[0].Name != "a/b" || p.Langs[0] != "Go" || !p.MergedKnown {
		t.Fatalf("totals: %+v", p)
	}
	if p.ActiveDays != 31+303+8 || p.Streak != p.ActiveDays || p.Contributions != p.ActiveDays {
		t.Fatalf("calendar: active %d streak %d contributions %d", p.ActiveDays, p.Streak, p.Contributions)
	}
	if len(p.Days) != 53*7 || p.Days[len(p.Days)-1] != '0' { // Saturday after today is still empty
		t.Fatalf("grid: %q", p.Days[len(p.Days)-7:])
	}
	if p.Focus != 0.901 {
		t.Fatalf("focus %v", p.Focus)
	}
}

func TestApplyPrunesOldBuckets(t *testing.T) {
	now := time.Date(2027, 2, 2, 0, 0, 0, 0, time.UTC)
	x := MonthOf(now)
	r := &Record{Buckets: []Bucket{bucket(x-14, x-14, 30, 1, "a/a"), bucket(x-12, x-3, 300, 1, "a/a")}}
	r.Apply(FetchResult{Login: "me", Buckets: []Bucket{bucket(x, x, 1, 1, "a/a")}}, now)
	if len(r.Buckets) != 2 || r.Buckets[0].From != x-12 {
		t.Fatalf("kept %+v", r.Buckets)
	}
}

func TestGovernorAIMD(t *testing.T) {
	g := NewGovernor(4, 16)
	g.Acquire()(false, false) // success: +1/limit
	if l, _, _, _, _ := g.Status(); l != 4.25 {
		t.Fatalf("after success %v", l)
	}
	g.Acquire()(false, true) // a timeout doesn't cut
	if l, _, _, _, f := g.Status(); l != 4.25 || f != 1 {
		t.Fatalf("after timeout %v failed %d", l, f)
	}
	g.Acquire()(true, false)
	g.Acquire()(true, false) // same burst: one cut
	if l, _, _, n, _ := g.Status(); math.Abs(l-4.25*0.5) > 1e-9 || n != 2 {
		t.Fatalf("after throttle %v limited %d", l, n)
	}
}

func TestGovernorComputeBudget(t *testing.T) {
	g := NewGovernor(8, 16)
	g.mu.Lock()
	g.credit, g.avg = 0.5, 1 // less credit than one average request
	g.mu.Unlock()
	started := make(chan struct{})
	go func() { g.Acquire()(false, false); close(started) }()
	select {
	case <-started:
		t.Fatal("started without credit")
	case <-time.After(300 * time.Millisecond): // 0.75s/s refill reaches 1s after ~0.67s
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("never refilled")
	}
}
