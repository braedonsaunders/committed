package github

// The ledger keeps each user's contributions as month-aligned buckets, so a
// refresh only asks GitHub for what can still change.
//
// The window is the current calendar month and the 11 before it. In month X a
// user is fetched once as two collections: the closed span X-11..X-1 and month X
// so far. Closed months never change, so after that a user costs only small
// month-to-date refreshes. When month X+1 starts, each user is rebased once;
// until a place's whole cohort is, the place keeps serving month X's window,
// which by then is complete.

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

// WindowMonths is how many calendar months a profile covers, the current one included.
const WindowMonths = 12

// Month counts months since year 0, so arithmetic on it is plain integer math.
type Month int

func MonthOf(t time.Time) Month {
	t = t.UTC()
	return Month(t.Year()*12 + int(t.Month()) - 1)
}

func (m Month) Start() time.Time {
	return time.Date(int(m)/12, time.Month(int(m)%12+1), 1, 0, 0, 0, 0, time.UTC)
}

func (m Month) String() string { return m.Start().Format("2006-01") }

// dayCount is how many calendar days [from, to) touches.
func dayCount(from, to time.Time) int {
	return int((to.Sub(from) + 24*time.Hour - 1) / (24 * time.Hour))
}

// Spec is a range of whole months to fetch as one contributionsCollection.
type Spec struct{ From, To Month }

// bounds is the time range of the spec, cut off at now for the current month.
func (s Spec) bounds(now time.Time) (time.Time, time.Time) {
	from, to := s.From.Start(), (s.To + 1).Start()
	if to.After(now) {
		to = now
	}
	return from, to
}

// RebaseSpecs are the two collections that cover month x's window: the 11 closed
// months as one span, and month x so far.
func RebaseSpecs(x Month) []Spec {
	return []Spec{{x - WindowMonths + 1, x - 1}, {x, x}}
}

// Bucket is one contributionsCollection: totals, daily counts and commits per public repo.
type Bucket struct {
	From     Month          `json:"from"`
	To       Month          `json:"to"`
	Upto     time.Time      `json:"upto"` // the data runs from From.Start() up to here
	Commits  int            `json:"commits"`
	PRs      int            `json:"prs"`
	Reviews  int            `json:"reviews"`
	Issues   int            `json:"issues"`
	Private  int            `json:"private"`
	Repos    int            `json:"repos"` // totalRepositoriesWithContributedCommits
	Merged   int            `json:"merged"`
	MergedOK bool           `json:"mergedOk"`
	Days     []int          `json:"days"`   // contributions per day from From.Start()
	ByRepo   map[string]int `json:"byRepo"` // public repositories only
}

// RepoMeta is the latest we know about a repository.
type RepoMeta struct {
	Stars int    `json:"s"`
	Lang  string `json:"l,omitempty"`
}

// Record is everything stored about one user.
type Record struct {
	Login     string              `json:"login"`
	Name      string              `json:"name"`
	Avatar    string              `json:"avatar"`
	Company   string              `json:"company"`
	Location  string              `json:"location"`
	Followers int                 `json:"followers"`
	Stars     int                 `json:"stars"` // on their own public repositories
	Repos     map[string]RepoMeta `json:"repos"`
	Buckets   []Bucket            `json:"buckets"`
	Fetched   time.Time           `json:"fetched"`
	Missing   bool                `json:"missing,omitempty"` // renamed or deleted
}

// Cover picks buckets that exactly tile month w's window, or nil if some month is missing.
func (r *Record) Cover(w Month) []Bucket {
	lo, hi := w-WindowMonths+1, w
	var walk func(m Month) []Bucket
	walk = func(m Month) []Bucket {
		if m > hi {
			return []Bucket{}
		}
		cands := []Bucket{}
		for _, b := range r.Buckets {
			if b.From == m && b.To <= hi {
				cands = append(cands, b)
			}
		}
		sort.Slice(cands, func(i, j int) bool { return cands[i].To > cands[j].To })
		for _, b := range cands {
			if rest := walk(b.To + 1); rest != nil {
				return append([]Bucket{b}, rest...)
			}
		}
		return nil
	}
	return walk(lo)
}

// Has reports whether the record has a bucket for exactly this spec.
func (r *Record) Has(s Spec) bool { return r.bucket(s) != nil }

func (r *Record) bucket(s Spec) *Bucket {
	for i := range r.Buckets {
		if r.Buckets[i].From == s.From && r.Buckets[i].To == s.To {
			return &r.Buckets[i]
		}
	}
	return nil
}

// Upto is how far the bucket for this spec reaches, zero if there is none.
func (r *Record) Upto(s Spec) time.Time {
	if b := r.bucket(s); b != nil {
		return b.Upto
	}
	return time.Time{}
}

// LastActive is the most recent day with any contribution.
func (r *Record) LastActive() time.Time {
	last := time.Time{}
	for _, b := range r.Buckets {
		for i := len(b.Days) - 1; i >= 0; i-- {
			if b.Days[i] > 0 {
				if d := b.From.Start().AddDate(0, 0, i); d.After(last) {
					last = d
				}
				break
			}
		}
	}
	return last
}

// Apply merges a fetch into the record and drops buckets too old for any window we still serve.
func (r *Record) Apply(f FetchResult, now time.Time) {
	r.Login = f.Login
	if f.Missing {
		r.Missing = true
		return
	}
	r.Missing = false
	r.Name, r.Avatar, r.Company, r.Location, r.Followers = f.Name, f.Avatar, f.Company, f.Location, f.Followers
	if f.Stars != nil {
		r.Stars = *f.Stars
	}
	if r.Repos == nil {
		r.Repos = map[string]RepoMeta{}
	}
	for n, m := range f.Repos {
		r.Repos[n] = m
	}
	for _, b := range f.Buckets {
		if old := r.bucket(Spec{b.From, b.To}); old != nil {
			*old = b
		} else {
			r.Buckets = append(r.Buckets, b)
		}
	}
	oldest := MonthOf(now) - WindowMonths // keeps last month's window servable
	kept := r.Buckets[:0]
	for _, b := range r.Buckets {
		if b.From >= oldest {
			kept = append(kept, b)
		}
	}
	r.Buckets = kept
	sort.Slice(r.Buckets, func(i, j int) bool {
		if r.Buckets[i].From != r.Buckets[j].From {
			return r.Buckets[i].From < r.Buckets[j].From
		}
		return r.Buckets[i].To < r.Buckets[j].To
	})
	used := map[string]bool{}
	for _, b := range r.Buckets {
		for n := range b.ByRepo {
			used[n] = true
		}
	}
	for n := range r.Repos {
		if !used[n] {
			delete(r.Repos, n)
		}
	}
	r.Fetched = now
}

// Profile builds what the site shows for month w's window, as of now.
func (r *Record) Profile(w Month, now time.Time) (Profile, bool) {
	buckets := r.Cover(w)
	if buckets == nil {
		return Profile{}, false
	}
	p := Profile{Login: r.Login, Name: r.Name, Avatar: r.Avatar, Company: r.Company, Location: r.Location, Followers: r.Followers, Stars: r.Stars}
	since := (w - WindowMonths + 1).Start()
	end := (w + 1).Start()
	if end.After(now) {
		end = now
	}
	nDays := dayCount(since, end)
	daily := make([]int, nDays)
	byRepo := map[string]int{}
	p.MergedKnown = true
	for _, b := range buckets {
		p.Commits += b.Commits
		p.PRs += b.PRs
		p.Reviews += b.Reviews
		p.Issues += b.Issues
		p.Private += b.Private
		p.Merged += b.Merged
		p.MergedKnown = p.MergedKnown && b.MergedOK
		p.Repos = max(p.Repos, b.Repos)
		off := int(b.From.Start().Sub(since).Hours() / 24)
		for i, c := range b.Days {
			if j := off + i; j >= 0 && j < nDays {
				daily[j] += c
			}
		}
		for n, c := range b.ByRepo {
			byRepo[n] += c
		}
	}
	p.Repos = max(p.Repos, len(byRepo))
	repos := make([]Repo, 0, len(byRepo))
	for n, c := range byRepo {
		m := r.Repos[n]
		lang := m.Lang
		if lang == "" {
			lang = "Other"
		}
		repos = append(repos, Repo{Name: n, Stars: m.Stars, Commits: c, Lang: lang})
	}
	sort.Slice(repos, func(i, j int) bool {
		if repos[i].Commits != repos[j].Commits {
			return repos[i].Commits > repos[j].Commits
		}
		return repos[i].Name < repos[j].Name
	})
	finishRepos(&p, repos)
	calendar(&p, daily, since, end)
	return p, true
}

// finishRepos fills reach, focus, top repos and languages from the commits per repo.
func finishRepos(p *Profile, repos []Repo) {
	langCommits := map[string]int{}
	for _, r := range repos {
		p.Reach += r.Stars
		if r.Lang != "Other" {
			langCommits[r.Lang] += r.Commits
		}
	}
	if len(repos) > 0 && p.Commits > 0 {
		p.Focus = min(1, float64(int(float64(repos[0].Commits)/float64(p.Commits)*1000+0.5))/1000)
	}
	p.TopRepos = repos[:min(6, len(repos))]
	langs := make([]string, 0, len(langCommits))
	for l := range langCommits {
		langs = append(langs, l)
	}
	sort.Slice(langs, func(i, j int) bool {
		if langCommits[langs[i]] != langCommits[langs[j]] {
			return langCommits[langs[i]] > langCommits[langs[j]]
		}
		return langs[i] < langs[j]
	})
	p.Langs = langs[:min(3, len(langs))]
}

// calendar lays the daily counts out as a Sunday-first grid of the last 53 weeks, with
// GitHub-style levels (quartiles of the active days), weekly totals, active days and the best streak.
func calendar(p *Profile, daily []int, since, end time.Time) {
	last := end.Add(-time.Nanosecond).Truncate(24 * time.Hour)
	gridStart := last.AddDate(0, 0, -int(last.Weekday())-(calendarWeeks-1)*7)
	nonzero := []int{}
	run := 0
	for _, c := range daily {
		p.Contributions += c
		if c > 0 {
			nonzero = append(nonzero, c)
			p.ActiveDays++
			run++
			p.Streak = max(p.Streak, run)
		} else {
			run = 0
		}
	}
	sort.Ints(nonzero)
	level := func(c int) byte {
		if c == 0 {
			return '0'
		}
		n := len(nonzero)
		switch {
		case c <= nonzero[n/4]:
			return '1'
		case c <= nonzero[n/2]:
			return '2'
		case c <= nonzero[3*n/4]:
			return '3'
		}
		return '4'
	}
	days := []byte(strings.Repeat("0", calendarWeeks*7))
	p.Weeks = make([]int, calendarWeeks)
	for i := range days {
		d := gridStart.AddDate(0, 0, i)
		if d.Before(since) || d.After(last) {
			continue
		}
		c := daily[int(d.Sub(since).Hours()/24)]
		days[i] = level(c)
		p.Weeks[i/7] += c
	}
	p.Days = string(days)
}

// ---------- fetching ----------

// FetchResult is what one request returned about one user.
type FetchResult struct {
	Login                           string
	Missing                         bool
	Err                             error
	Name, Avatar, Company, Location string
	Followers                       int
	Stars                           *int
	Repos                           map[string]RepoMeta
	Buckets                         []Bucket
}

const collectionFields = `fragment C on ContributionsCollection {
  totalCommitContributions totalPullRequestContributions totalPullRequestReviewContributions totalIssueContributions
  restrictedContributionsCount totalRepositoriesWithContributedCommits
  contributionCalendar { weeks { contributionDays { date contributionCount } } }
  commitContributionsByRepository(maxRepositories: 100) { contributions { totalCount } repository { nameWithOwner stargazerCount isPrivate primaryLanguage { name } } }
}`

type collectionData struct {
	TotalCommitContributions                int
	TotalPullRequestContributions           int
	TotalPullRequestReviewContributions     int
	TotalIssueContributions                 int
	RestrictedContributionsCount            int
	TotalRepositoriesWithContributedCommits int
	ContributionCalendar                    struct {
		Weeks []struct {
			ContributionDays []struct {
				Date              string
				ContributionCount int
			}
		}
	}
	CommitContributionsByRepository []struct {
		Contributions struct{ TotalCount int }
		Repository    struct {
			NameWithOwner   string
			StargazerCount  int
			IsPrivate       bool
			PrimaryLanguage *struct{ Name string }
		}
	}
}

// Ledger fetches buckets for batches of users through one paced collector.
type Ledger struct {
	c      *collector
	splits atomic.Int64 // batches GitHub couldn't answer in time
}

// Splits is how many batches have timed out and been split so far.
func (l *Ledger) Splits() int64 { return l.splits.Load() }

func NewLedger(client HTTPGithubClient, gov *Governor) *Ledger {
	return &Ledger{c: &collector{client: client, gov: gov}}
}

// Stats is how many queries and rate-limit points the ledger has used.
func (l *Ledger) Stats() (int64, int64) { return l.c.queries.Load(), l.c.cost.Load() }

// SearchCohort lists up to max users the search finds, most-followed first.
func (l *Ledger) SearchCohort(q string, max int) ([]Profile, int, int, error) {
	return l.c.searchCohort(q, max)
}

func mergedQuery(login string, s Spec, now time.Time) string {
	from, to := s.bounds(now)
	if !to.Before((s.To + 1).Start()) {
		return fmt.Sprintf("author:%s is:pr is:merged is:public merged:%s..%s", login, from.Format("2006-01-02"), to.AddDate(0, 0, -1).Format("2006-01-02"))
	}
	return fmt.Sprintf("author:%s is:pr is:merged is:public merged:>=%s", login, from.Format("2006-01-02"))
}

// Fetch loads the specs for each login, splitting batches GitHub can't answer
// in time. withStars also loads the stars on the user's own repositories.
func (l *Ledger) Fetch(logins []string, specs []Spec, withStars bool, now time.Time) map[string]FetchResult {
	out := map[string]FetchResult{}
	l.fetch(logins, specs, withStars, now, out)
	return out
}

func (l *Ledger) fetch(logins []string, specs []Spec, withStars bool, now time.Time, out map[string]FetchResult) {
	attempts := 3
	if len(logins) == 1 {
		attempts = maxAttempts
	}
	res, err := l.request(logins, specs, withStars, now, attempts)
	if err == nil {
		for _, login := range logins {
			if r, ok := res[login]; ok {
				out[login] = r
			} else if len(logins) > 1 {
				l.fetch([]string{login}, specs, withStars, now, out)
			} else {
				out[login] = FetchResult{Login: login, Err: fmt.Errorf("no data")}
			}
		}
		return
	}
	if len(logins) > 1 {
		l.splits.Add(1)
		log.Printf("Batch of %d failed (%.80v), splitting", len(logins), err)
		half := len(logins) / 2
		l.fetch(logins[:half], specs, withStars, now, out)
		l.fetch(logins[half:], specs, withStars, now, out)
		return
	}
	if len(specs) > 1 { // one user, too slow as a whole: one collection at a time
		login := logins[0]
		whole := FetchResult{Login: login}
		for i, s := range specs {
			part := map[string]FetchResult{}
			l.fetch(logins, []Spec{s}, withStars && i == 0, now, part)
			r := part[login]
			if r.Err != nil || r.Missing {
				out[login] = r
				return
			}
			if i == 0 {
				whole = r
			} else {
				whole.Buckets = append(whole.Buckets, r.Buckets...)
				for n, m := range r.Repos {
					whole.Repos[n] = m
				}
			}
		}
		out[login] = whole
		return
	}
	out[logins[0]] = FetchResult{Login: logins[0], Err: err}
}

func (l *Ledger) request(logins []string, specs []Spec, withStars bool, now time.Time, attempts int) (map[string]FetchResult, error) {
	parts := []string{}
	stars := ""
	if withStars {
		stars = "repositories(first: 100, ownerAffiliations: OWNER, privacy: PUBLIC, isFork: false, orderBy: {field: STARGAZERS, direction: DESC}) { nodes { stargazerCount } }"
	}
	for i, login := range logins {
		cols := []string{}
		for j, s := range specs {
			from, to := s.bounds(now)
			// GitHub counts the day `to` falls on, so a closed range ends on the last second of its last day
			if to.Equal((s.To + 1).Start()) {
				to = to.Add(-time.Second)
			}
			cols = append(cols, fmt.Sprintf(`c%d: contributionsCollection(from: %q, to: %q) { ...C }`, j, from.Format(time.RFC3339), to.Format(time.RFC3339)))
			parts = append(parts, fmt.Sprintf("m%d_%d: search(type: ISSUE, query: %s, first: 0) { issueCount }", i, j, quote(mergedQuery(login, s, now))))
		}
		parts = append(parts, fmt.Sprintf("u%d: user(login: %s) { login name avatarUrl company location followers { totalCount } %s %s }", i, quote(login), stars, strings.Join(cols, " ")))
	}
	response, err := l.c.query(strings.Join(parts, " "), collectionFields, attempts)
	if err != nil {
		return nil, err
	}
	out := map[string]FetchResult{}
	for i, login := range logins {
		raw := response.Data[fmt.Sprintf("u%d", i)]
		if len(raw) == 0 || string(raw) == "null" {
			for _, e := range response.Errors {
				if e.Type == "NOT_FOUND" && len(e.Path) > 0 && e.Path[0] == fmt.Sprintf("u%d", i) {
					out[login] = FetchResult{Login: login, Missing: true}
				}
			}
			continue
		}
		var u struct {
			Login, Name, AvatarURL, Company, Location string
			Followers                                 struct{ TotalCount int }
			Repositories                              *struct {
				Nodes []struct{ StargazerCount int }
			}
		}
		var cols map[string]json.RawMessage
		if json.Unmarshal(raw, &u) != nil || json.Unmarshal(raw, &cols) != nil {
			continue
		}
		r := FetchResult{Login: u.Login, Name: u.Name, Avatar: u.AvatarURL, Company: u.Company, Location: u.Location, Followers: u.Followers.TotalCount, Repos: map[string]RepoMeta{}}
		if u.Repositories != nil {
			n := 0
			for _, node := range u.Repositories.Nodes {
				n += node.StargazerCount
			}
			r.Stars = &n
		}
		ok := true
		for j, s := range specs {
			var cd *collectionData
			if json.Unmarshal(cols[fmt.Sprintf("c%d", j)], &cd) != nil || cd == nil {
				ok = false
				break
			}
			b := toBucket(s, cd, now, r.Repos)
			var m *struct{ IssueCount int }
			if rawM := response.Data[fmt.Sprintf("m%d_%d", i, j)]; len(rawM) > 0 {
				json.Unmarshal(rawM, &m)
			}
			if m != nil {
				b.Merged, b.MergedOK = m.IssueCount, true
			}
			r.Buckets = append(r.Buckets, b)
		}
		if ok {
			out[login] = r
		}
	}
	return out, nil
}

func toBucket(s Spec, cd *collectionData, now time.Time, meta map[string]RepoMeta) Bucket {
	from, to := s.bounds(now)
	b := Bucket{
		From: s.From, To: s.To, Upto: to,
		Commits: cd.TotalCommitContributions, PRs: cd.TotalPullRequestContributions, Reviews: cd.TotalPullRequestReviewContributions,
		Issues: cd.TotalIssueContributions, Private: cd.RestrictedContributionsCount, Repos: cd.TotalRepositoriesWithContributedCommits,
		Days:   make([]int, dayCount(from, to)),
		ByRepo: map[string]int{},
	}
	for _, w := range cd.ContributionCalendar.Weeks {
		for _, d := range w.ContributionDays {
			t, err := time.Parse("2006-01-02", d.Date)
			if err != nil {
				continue
			}
			if i := int(t.Sub(from).Hours() / 24); i >= 0 && i < len(b.Days) {
				b.Days[i] = d.ContributionCount
			}
		}
	}
	// Public repositories only: the token's own access must not leak private names.
	for _, c := range cd.CommitContributionsByRepository {
		if c.Repository.IsPrivate {
			continue
		}
		b.ByRepo[c.Repository.NameWithOwner] += c.Contributions.TotalCount
		lang := ""
		if c.Repository.PrimaryLanguage != nil {
			lang = c.Repository.PrimaryLanguage.Name
		}
		meta[c.Repository.NameWithOwner] = RepoMeta{Stars: c.Repository.StargazerCount, Lang: lang}
	}
	return b
}
