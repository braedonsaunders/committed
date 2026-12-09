package main

// The daemon keeps every place fresh from one paced stream of requests,
// replacing a lane per place. It stores each user once, as month buckets
// (github/ledger.go), and writes data/raw/<place>.json whenever a place's whole
// cohort covers the same window, so assemble.mjs and the site are unchanged.
//
// Work, most urgent first:
//   0  a user with no servable window: rebase (the closed span and month to date)
//   1  a user who covers last month but not this one (a new month began): rebase
//   2  month to date older than a day (active in the last 30 days) or a week (dormant)

import (
	"bufio"
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"most-active-github-users-counter/github"
	"most-active-github-users-counter/net"
	"most-active-github-users-counter/output"
	"most-active-github-users-counter/top"
)

const (
	cohortSize   = 1000 // at least; bigger communities get more, see cohortSizeFor
	cohortMaxAge = 7 * 24 * time.Hour
	activeWithin = 30 * 24 * time.Hour
	activeEvery  = 24 * time.Hour
	dormantEvery = 7 * 24 * time.Hour
	deadAfter    = 2 // failures before a user is left out of a place as skipped (still retried)
	writeEvery   = 10 * time.Minute
	// Every request costs about one rate-limit point however many users it
	// covers, and points (5,000 an hour) are the binding limit, so batches are
	// as big as GitHub's 10-second request timeout allows. Weights estimate a
	// user's share of that time from their commits.
	rebaseCapacity = 2.0
	mtdCapacity    = 2.0
)

var priority = []string{"canada", "united states", "india", "germany", "uk", "japan", "brazil", "france", "australia", "china", "netherlands", "spain", "italy", "poland", "sweden"}

type cohort struct {
	Preset         string           `json:"preset"`
	Generated      time.Time        `json:"generated"`
	TotalUserCount int              `json:"totalUserCount"`
	MinFollowers   int              `json:"minFollowers"`
	Users          []github.Profile `json:"users"`  // only the search's fields
	Seeded         bool             `json:"seeded"` // from a lane's raw file, so commits are known
}

type place struct {
	name, slug string
	rank       int
	cohort     *cohort
	dirty      bool
	written    time.Time
	window     github.Month
}

type entry struct {
	login    string
	rank     int
	places   []*place
	light    []github.Bucket // buckets without days or repos: enough to plan
	commits  int
	known    bool // commits is a measurement, not a default
	active   time.Time
	failures int
	retryAt  time.Time
	missing  bool
	busy     bool
}

type task struct {
	e      *entry
	class  int
	key    float64
	rebase bool
}

type daemon struct {
	mu       sync.Mutex
	dir, raw string
	led      *github.Ledger
	gov      *github.Governor
	places   []*place
	users    map[string]*entry
	queue    []task
	queueAt  time.Time
	once     bool
	scale    float64       // batch size multiplier: shrinks when batches time out, regrows while they don't
	publish  time.Duration // run web/scripts/deploy.sh this often when places changed; 0 = never
	changed  atomic.Bool
	fetched  atomic.Int64
	failed   atomic.Int64
	started  time.Time
	until    time.Time    // --for: no new work after this
	working  atomic.Int64 // batches in flight
}

// failure is what a scheduled run hands the next about users GitHub couldn't
// answer, so they keep their backoff instead of being retried every run.
type failure struct {
	Failures int       `json:"failures"`
	RetryAt  time.Time `json:"retryAt"`
}

func (d *daemon) failuresPath() string { return filepath.Join(d.dir, "failures.json") }

func (d *daemon) loadFailures() {
	b, err := os.ReadFile(d.failuresPath())
	if err != nil {
		return
	}
	var m map[string]failure
	if json.Unmarshal(b, &m) != nil {
		return
	}
	for login, f := range m {
		if e := d.users[login]; e != nil && len(e.light) == 0 {
			e.failures, e.retryAt = f.Failures, f.RetryAt
		}
	}
}

func (d *daemon) saveFailures() {
	d.mu.Lock()
	m := map[string]failure{}
	for login, e := range d.users {
		if e.failures > 0 {
			m[login] = failure{e.failures, e.retryAt}
		}
	}
	d.mu.Unlock()
	if err := writeJSON(d.failuresPath(), m); err != nil {
		log.Printf("saving failures: %v", err)
	}
}

func runDaemon(token, dir, raw, only string, budget float64, inflight int, once bool, publish, runFor time.Duration) {
	d := &daemon{dir: dir, raw: raw, users: map[string]*entry{}, once: once, started: time.Now(), publish: publish, scale: 1}
	if runFor > 0 {
		d.until = d.started.Add(runFor)
	}
	d.gov = github.NewGovernor(budget, inflight)
	d.led = github.NewLedger(github.NewGithubClient(net.TokenAuth(token)), d.gov)
	for _, sub := range []string{"users", "cohorts"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o755); err != nil {
			log.Fatal(err)
		}
	}
	if err := os.MkdirAll(raw, 0o755); err != nil {
		log.Fatal(err)
	}
	d.loadPlaces(only)
	d.loadUsers()
	d.loadFailures()
	for _, p := range d.places { // a fresh checkout (CI) has the store but no place files yet
		if _, err := os.Stat(filepath.Join(d.raw, p.slug+".json")); err != nil {
			p.dirty = true
		}
	}
	log.Printf("daemon: %d places, %d users, %d with stored data", len(d.places), len(d.users), d.stored())

	go d.cohortLoop()
	for i := 0; i < inflight+2; i++ {
		go d.worker()
	}
	go d.statusLoop()
	if publish > 0 {
		go d.publishLoop()
	}
	for {
		d.writePlaces(false)
		d.saveFailures()
		if !d.until.IsZero() && time.Now().After(d.until) {
			for wait := time.Now().Add(3 * time.Minute); d.working.Load() > 0 && time.Now().Before(wait); {
				time.Sleep(time.Second)
			}
			d.writePlaces(true)
			d.saveFailures()
			log.Printf("daemon: time's up (%d batches abandoned in flight)", d.working.Load())
			return
		}
		if once && d.finished() {
			d.writePlaces(true)
			log.Printf("daemon: done")
			return
		}
		time.Sleep(time.Minute)
	}
}

// ---------- storage ----------

func shardOf(login string) string {
	s := strings.ToLower(login)
	if len(s) < 2 {
		s += "_"
	}
	return s[:2]
}

func (d *daemon) userPath(login string) string {
	l := strings.ToLower(login)
	return filepath.Join(d.dir, "users", shardOf(l), l+".json")
}

func writeJSON(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (d *daemon) loadRecord(login string) *github.Record {
	b, err := os.ReadFile(d.userPath(login))
	if err != nil {
		return nil
	}
	r := &github.Record{}
	if json.Unmarshal(b, r) != nil {
		return nil
	}
	return r
}

func lightOf(r *github.Record) []github.Bucket {
	out := make([]github.Bucket, len(r.Buckets))
	for i, b := range r.Buckets {
		out[i] = github.Bucket{From: b.From, To: b.To, Upto: b.Upto, Commits: b.Commits}
	}
	return out
}

func (d *daemon) learn(e *entry, r *github.Record) {
	e.light = lightOf(r)
	e.known = true
	e.missing = r.Missing
	e.active = r.LastActive()
	e.commits = 0
	for _, b := range r.Cover(github.MonthOf(time.Now())) {
		e.commits += b.Commits
	}
}

// ---------- places and cohorts ----------

func (d *daemon) loadPlaces(only string) {
	want := map[string]bool{}
	for _, n := range strings.Split(only, ",") {
		if n = strings.TrimSpace(n); n != "" {
			want[n] = true
		}
	}
	prio := map[string]int{}
	for i, n := range priority {
		prio[n] = i
	}
	type cand struct {
		p   *place
		has bool
		gen string
		pr  int
	}
	cands := []cand{}
	for name := range PRESETS {
		if len(want) > 0 && !want[name] {
			continue
		}
		if name == "worldwide" { // the site pools every place's cohort into Worldwide; a location-free search can't be sorted by followers
			continue
		}
		p := &place{name: name, slug: strings.ReplaceAll(name, " ", "_")}
		c := cand{p: p, pr: len(priority)}
		if i, ok := prio[name]; ok {
			c.pr = i
		}
		var raw output.RawLocation
		if b, err := os.ReadFile(filepath.Join(d.raw, p.slug+".json")); err == nil && json.Unmarshal(b, &raw) == nil {
			c.has, c.gen = true, raw.Generated
		}
		if b, err := os.ReadFile(filepath.Join(d.dir, "cohorts", p.slug+".json")); err == nil {
			co := &cohort{}
			if json.Unmarshal(b, co) == nil {
				p.cohort = co
			}
		}
		if p.cohort == nil && c.has { // the lanes already searched this place: reuse their cohort
			p.cohort = &cohort{Preset: name, TotalUserCount: raw.TotalUserCount, MinFollowers: raw.MinFollowers, Seeded: true}
			p.cohort.Generated, _ = time.Parse(time.RFC3339, raw.Generated)
			for _, u := range raw.Users {
				p.cohort.Users = append(p.cohort.Users, github.Profile{Login: u.Login, Name: u.Name, Avatar: u.Avatar, Company: u.Company, Location: u.Location, Followers: u.Followers, Commits: u.Commits})
			}
			for _, s := range raw.Skipped {
				p.cohort.Users = append(p.cohort.Users, github.Profile{Login: s})
			}
			writeJSON(filepath.Join(d.dir, "cohorts", p.slug+".json"), p.cohort)
		}
		cands = append(cands, c)
	}
	// places nobody has collected first, in priority order; then the stalest
	sort.Slice(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.has != b.has {
			return !a.has
		}
		if !a.has {
			if a.pr != b.pr {
				return a.pr < b.pr
			}
			return a.p.name < b.p.name
		}
		return a.gen < b.gen
	})
	for i, c := range cands {
		c.p.rank = i
		d.places = append(d.places, c.p)
	}
	for _, p := range d.places {
		d.register(p)
	}
}

// register indexes a place's cohort. Call with d.mu held (or before workers start).
func (d *daemon) register(p *place) {
	if p.cohort == nil {
		return
	}
	for _, u := range p.cohort.Users {
		k := strings.ToLower(u.Login)
		e := d.users[k]
		if e == nil {
			e = &entry{login: u.Login, rank: p.rank, commits: u.Commits, known: p.cohort.Seeded}
			d.users[k] = e
		}
		e.rank = min(e.rank, p.rank)
		seen := false
		for _, q := range e.places {
			seen = seen || q == p
		}
		if !seen {
			e.places = append(e.places, p)
		}
	}
	p.dirty = true
}

func (d *daemon) loadUsers() {
	n := 0
	for _, e := range d.users {
		if r := d.loadRecord(e.login); r != nil {
			d.learn(e, r)
			n++
		}
	}
}

func (d *daemon) stored() int {
	n := 0
	for _, e := range d.users {
		if len(e.light) > 0 {
			n++
		}
	}
	return n
}

// cohortSizeFor scales a place's cohort with its GitHub population: about one
// developer per 275 users (Canada's ratio at 1,000), at least 1,000 and at most
// 10,000. A flat 1,000 cut the United States off at ~1,550 followers against
// Canada's ~250, so its list was celebrities rather than its most active people.
func cohortSizeFor(total int) int {
	n := (total/275 + 125) / 250 * 250
	return min(max(n, cohortSize), 10000)
}

// undersized is true when a cohort was searched at a smaller size than its population calls for.
func undersized(c *cohort) bool {
	want := min(cohortSizeFor(c.TotalUserCount), c.TotalUserCount)
	return float64(len(c.Users)) < 0.9*float64(want)
}

func (d *daemon) cohortLoop() {
	for {
		d.mu.Lock()
		var due *place
		for _, p := range d.places {
			if p.cohort == nil {
				due = p
				break
			}
		}
		if due == nil {
			for _, p := range d.places {
				if time.Since(p.cohort.Generated) > cohortMaxAge && (due == nil || p.cohort.Generated.Before(due.cohort.Generated)) {
					due = p
				}
			}
		}
		if due == nil {
			for _, p := range d.places {
				if undersized(p.cohort) && (due == nil || p.cohort.TotalUserCount > due.cohort.TotalUserCount) {
					due = p
				}
			}
		}
		d.mu.Unlock()
		if due == nil {
			time.Sleep(10 * time.Minute)
			continue
		}
		pr := Preset(due.name)
		q := top.Query(top.Options{Locations: pr.include, ExcludeLocations: pr.exclude})
		size := cohortSize
		if due.cohort != nil {
			size = cohortSizeFor(due.cohort.TotalUserCount)
		}
		users, total, minFollowers, err := d.led.SearchCohort(q, size)
		if err == nil && cohortSizeFor(total) > size { // first sight of a big place
			users, total, minFollowers, err = d.led.SearchCohort(q, cohortSizeFor(total))
		}
		if err != nil {
			log.Printf("cohort %s failed: %v", due.name, err)
			time.Sleep(5 * time.Minute)
			continue
		}
		co := &cohort{Preset: due.name, Generated: time.Now().UTC(), TotalUserCount: total, MinFollowers: minFollowers, Users: users}
		writeJSON(filepath.Join(d.dir, "cohorts", due.slug+".json"), co)
		d.mu.Lock()
		due.cohort = co
		d.register(due)
		d.queueAt = time.Time{}
		d.mu.Unlock()
		log.Printf("cohort %s: %d users of %d", due.name, len(users), total)
	}
}

// ---------- scheduling ----------

func (d *daemon) classify(e *entry, now time.Time) (task, bool) {
	if e.missing || e.busy || now.Before(e.retryAt) || len(e.places) == 0 {
		return task{}, false
	}
	x := github.MonthOf(now)
	r := &github.Record{Buckets: e.light}
	covX, covPrev := r.Cover(x) != nil, r.Cover(x-1) != nil
	switch {
	case !covX && !covPrev:
		return task{e, 0, float64(e.rank), true}, true
	case !covX: // a new month: rebase onto its window; the place serves last month's until then
		return task{e, 1, float64(e.rank), true}, true
	}
	every := dormantEvery
	if now.Sub(e.active) < activeWithin {
		every = activeEvery
	}
	if age := now.Sub(r.Upto(github.Spec{From: x, To: x})); age > every {
		return task{e, 2, -age.Hours(), false}, true
	}
	return task{}, false
}

func weight(t task) float64 {
	if !t.e.known {
		return rebaseCapacity // a stranger may be anyone: alone, so a heavy one cannot time out a batch
	}
	if t.rebase {
		return 0.6 + float64(t.e.commits)/3000 // GitHub takes ~1s per developer to rebase; batches of ~3 stay well inside its 10s timeout
	}
	return 0.08 + float64(t.e.commits)/12/2000
}

// next hands a worker its next batch: users of the most urgent class, packed by weight.
func (d *daemon) next() ([]*entry, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	if !d.until.IsZero() && now.After(d.until) {
		return nil, false
	}
	if len(d.queue) == 0 || now.Sub(d.queueAt) > 30*time.Second {
		d.queue = d.queue[:0]
		for _, e := range d.users {
			if t, ok := d.classify(e, now); ok {
				d.queue = append(d.queue, t)
			}
		}
		sort.Slice(d.queue, func(i, j int) bool {
			if d.queue[i].class != d.queue[j].class {
				return d.queue[i].class < d.queue[j].class
			}
			return d.queue[i].key < d.queue[j].key
		})
		d.queueAt = now
	}
	batch, rebase, load := []*entry{}, false, 0.0
	rest := d.queue[:0]
	for i, t := range d.queue {
		if t.e.busy {
			continue
		}
		if len(batch) == 0 {
			rebase = t.rebase
		}
		capacity := mtdCapacity * d.scale
		if rebase {
			capacity = rebaseCapacity * d.scale
		}
		if t.rebase == rebase && (len(batch) == 0 || load+weight(t) <= capacity) {
			batch = append(batch, t.e)
			load += weight(t)
			t.e.busy = true
			if load >= capacity {
				rest = append(rest, d.queue[i+1:]...)
				break
			}
			continue
		}
		rest = append(rest, t)
	}
	d.queue = rest
	return batch, rebase
}

func (d *daemon) worker() {
	for {
		batch, rebase := d.next()
		if len(batch) == 0 {
			time.Sleep(5 * time.Second)
			continue
		}
		now := time.Now().UTC()
		x := github.MonthOf(now)
		specs := []github.Spec{{From: x, To: x}}
		if rebase {
			specs = github.RebaseSpecs(x)
		}
		logins := make([]string, len(batch))
		for i, e := range batch {
			logins[i] = e.login
		}
		before := d.led.Splits()
		d.working.Add(1)
		res := d.led.Fetch(logins, specs, rebase, now)
		d.mu.Lock()
		if d.led.Splits() > before { // GitHub is slow right now: smaller batches
			d.scale = max(0.1, d.scale*0.7)
		} else {
			d.scale = min(1.5, d.scale*1.02) // solo successes count too, or a collapsed scale never recovers
		}
		d.mu.Unlock()
		for _, e := range batch {
			d.apply(e, res[e.login], now)
		}
		d.working.Add(-1) // only once its users are saved
	}
}

func (d *daemon) apply(e *entry, r github.FetchResult, now time.Time) {
	var rec *github.Record
	if r.Err == nil && (r.Missing || len(r.Buckets) > 0) {
		rec = d.loadRecord(e.login)
		if rec == nil {
			rec = &github.Record{}
		}
		rec.Apply(r, now)
		if rec.Login == "" {
			rec.Login = e.login
		}
		if err := writeJSON(d.userPath(e.login), rec); err != nil {
			log.Printf("saving %s: %v", e.login, err)
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	e.busy = false
	if rec == nil {
		e.failures++
		e.retryAt = now.Add(min(10*time.Minute<<min(e.failures-1, 7), 24*time.Hour))
		d.failed.Add(1)
		log.Printf("failed %s (%d): %v", e.login, e.failures, r.Err)
		if e.failures == 1 && len(e.light) == 0 || e.failures == deadAfter { // now skipped: its places may be complete without it
			for _, p := range e.places {
				p.dirty = true
			}
		}
		return
	}
	e.failures = 0
	d.learn(e, rec)
	d.fetched.Add(1)
	for _, p := range e.places {
		p.dirty = true
	}
}

// ---------- output ----------

// writePlaces writes every dirty place whose cohort covers one window.
func (d *daemon) writePlaces(force bool) {
	d.mu.Lock()
	due := []*place{}
	for _, p := range d.places {
		if p.cohort != nil && p.dirty && (force || time.Since(p.written) > writeEvery) {
			due = append(due, p)
		}
	}
	d.mu.Unlock()
	for _, p := range due {
		d.writePlace(p)
	}
}

func (d *daemon) writePlace(p *place) {
	now := time.Now().UTC()
	x := github.MonthOf(now)
	d.mu.Lock()
	members, skipped := []*entry{}, []string{}
	ready := map[github.Month]int{}
	for _, u := range p.cohort.Users {
		e := d.users[strings.ToLower(u.Login)]
		// skipped: gone from GitHub, or GitHub can't answer for them and we have nothing
		// stored (someone with data still counts, on what we already have)
		if e == nil || e.missing || e.failures >= deadAfter || (e.failures > 0 && len(e.light) == 0) {
			if e != nil && !e.missing {
				skipped = append(skipped, u.Login)
			}
			continue
		}
		members = append(members, e)
		r := &github.Record{Buckets: e.light}
		for _, w := range []github.Month{x, x - 1} {
			if r.Cover(w) != nil {
				ready[w]++
			}
		}
	}
	window := github.Month(0)
	for _, w := range []github.Month{x, x - 1} {
		if ready[w] == len(members) && len(members) > 0 {
			window = w
			break
		}
	}
	p.dirty = false
	d.mu.Unlock()
	if window == 0 {
		return
	}
	profiles := []github.Profile{}
	for _, e := range members {
		rec := d.loadRecord(e.login)
		if rec == nil {
			return
		}
		prof, ok := rec.Profile(window, now)
		if !ok {
			return
		}
		if github.IsOptedOut(prof.Login) {
			continue
		}
		prof.PresetMatches = presetMatches(prof.Location)
		profiles = append(profiles, prof)
	}
	sort.SliceStable(profiles, func(i, j int) bool { return profiles[i].Followers > profiles[j].Followers })
	q, c := d.led.Stats()
	raw := output.RawLocation{
		Preset: p.name, Title: PresetTitle(p.name), Include: Preset(p.name).include, Exclude: Preset(p.name).exclude,
		Checksum: PresetChecksum(p.name), Generated: now.Format(time.RFC3339),
		Since: (window - github.WindowMonths + 1).Start().Format(time.RFC3339), Consider: cohortSizeFor(p.cohort.TotalUserCount),
		TotalUserCount: p.cohort.TotalUserCount, MinFollowers: p.cohort.MinFollowers, Skipped: skipped,
		Stats: github.CollectStats{Queries: q, Cost: c}, Users: profiles,
	}
	path := filepath.Join(d.raw, p.slug+".json")
	f, err := os.Create(path + ".tmp")
	if err != nil {
		log.Printf("writing %s: %v", p.slug, err)
		return
	}
	w := bufio.NewWriter(f)
	if err := output.JSONOutput(raw, w); err == nil {
		w.Flush()
	}
	f.Close()
	if err := os.Rename(path+".tmp", path); err != nil {
		log.Printf("writing %s: %v", p.slug, err)
		return
	}
	d.changed.Store(true)
	d.mu.Lock()
	first := p.written.IsZero()
	p.written, p.window = time.Now(), window
	d.mu.Unlock()
	if first {
		log.Printf("Collected %s: %d users, window %s to now (%d skipped)", p.name, len(profiles), (window - github.WindowMonths + 1), len(skipped))
	}
}

// finished is true when every place is written and nothing urgent is left.
func (d *daemon) finished() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, p := range d.places {
		if p.cohort == nil || p.written.IsZero() {
			return false
		}
	}
	now := time.Now()
	for _, e := range d.users {
		if t, ok := d.classify(e, now); ok && t.class <= 1 {
			return false
		}
		if e.busy {
			return false
		}
	}
	return true
}

// publishLoop deploys the site when places changed since the last deploy.
func (d *daemon) publishLoop() {
	for {
		time.Sleep(d.publish)
		if !d.changed.Swap(false) {
			continue
		}
		start := time.Now()
		cmd := exec.Command("bash", "scripts/deploy.sh")
		cmd.Dir = "web"
		out, err := cmd.CombinedOutput()
		if err != nil {
			d.changed.Store(true) // try again next time
			log.Printf("publish failed after %v: %v\n%s", time.Since(start).Round(time.Second), err, tail(string(out), 1500))
			continue
		}
		log.Printf("published in %v", time.Since(start).Round(time.Second))
	}
}

func tail(s string, n int) string {
	if len(s) > n {
		return s[len(s)-n:]
	}
	return s
}

func (d *daemon) statusLoop() {
	var lastQ, lastC int64
	for {
		time.Sleep(time.Minute)
		d.mu.Lock()
		now := time.Now()
		classes := [3]int{}
		for _, e := range d.users {
			if t, ok := d.classify(e, now); ok {
				classes[t.class]++
			}
		}
		scale := d.scale
		written := 0
		for _, p := range d.places {
			if !p.written.IsZero() {
				written++
			}
		}
		d.mu.Unlock()
		limit, used, inflight, limited, failedReq := d.gov.Status()
		mins := time.Since(d.started).Minutes()
		q, c := d.led.Stats()
		dq, dc := q-lastQ, c-lastC
		lastQ, lastC = q, c
		log.Printf("status: places %d/%d | todo new %d, new month %d, stale %d | fetched %d (%.0f/min) failed %d | concurrency %.1f inflight %d, %.0fs of responses (budget %.0fs) | batch x%.2f | %d queries %d points | limited %d errors %d",
			written, len(d.places), classes[0], classes[1], classes[2], d.fetched.Load(), float64(d.fetched.Load())/mins, d.failed.Load(), limit, inflight, used, d.gov.Rate()*60, scale, dq, dc, limited, failedReq)
	}
}
