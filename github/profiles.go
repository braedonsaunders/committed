package github

// The uncapped collector behind --output json: a light user search for the
// cohort, then batched per-user detail queries and batched merged-PR counts.

import (
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Repo is one repository a user committed to in the window.
type Repo struct {
	Name    string `json:"name"`
	Stars   int    `json:"stars"`
	Commits int    `json:"commits"`
	Lang    string `json:"lang"`
}

// Profile is everything the site shows about a user, over the last year.
type Profile struct {
	Login         string   `json:"login"`
	Name          string   `json:"name"`
	Avatar        string   `json:"avatar"`
	Company       string   `json:"company"`
	Location      string   `json:"location"`
	Followers     int      `json:"followers"`
	Langs         []string `json:"langs"`
	Commits       int      `json:"commits"`
	PRs           int      `json:"prs"`
	Merged        int      `json:"merged"`
	Reviews       int      `json:"reviews"`
	Issues        int      `json:"issues"`
	Private       int      `json:"private"`
	Repos         int      `json:"repos"`
	Reach         int      `json:"reach"`
	Stars         int      `json:"stars"`
	ActiveDays    int      `json:"activeDays"`
	Streak        int      `json:"streak"`
	Focus         float64  `json:"focus"`
	TopRepos      []Repo   `json:"topRepos"`
	Weeks         []int    `json:"weeks"`
	Days          string   `json:"days"`
	Contributions int      `json:"contributions"` // calendar total, public + private
	MergedKnown   bool     `json:"mergedKnown"`   // false if the merged-PR search never succeeded
	PresetMatches int      `json:"presetMatches"` // presets whose terms match the location (set by main)
}

// CollectStats measures what a collection cost.
type CollectStats struct {
	Queries int64   `json:"queries"`
	Cost    int64   `json:"cost"` // GraphQL rate-limit points
	Seconds float64 `json:"seconds"`
}

// Collection is the result of collecting one location.
type Collection struct {
	Since          time.Time
	TotalUserCount int
	MinFollowers   int
	Users          []Profile
	Skipped        []string
	Stats          CollectStats
}

const (
	searchPageSize  = 100
	detailBatchSize = 5  // contributionsCollection is slow; GitHub stops a query after ~10s
	mergedBatchSize = 25 // issueCount-only searches are cheap
	maxAttempts     = 8  // per request, before a batch is split or a user given up on
	repoFields      = 100
)

type gqlError struct {
	Type    string
	Message string
	Path    []interface{}
}

type gqlResponse struct {
	Data    map[string]json.RawMessage
	Errors  []gqlError
	Message string // REST-style error body, e.g. a secondary rate limit
}

type collector struct {
	client  HTTPGithubClient
	gov     *Governor // paces requests by GitHub's server time; nil = unpaced
	queries atomic.Int64
	cost    atomic.Int64
}

// graphql runs one query, adding `rateLimit { cost }` to measure it.
func (c *collector) graphql(selection string, fragments string) (gqlResponse, error) {
	query := fmt.Sprintf("query { rateLimit { cost } %s }\n%s", selection, fragments)
	request, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return gqlResponse{}, err
	}
	c.queries.Add(1)
	done := c.gov.Acquire()
	body, err := c.client.Request("https://api.github.com/graphql", string(request))
	var response gqlResponse
	if err == nil && json.Unmarshal(body, &response) != nil {
		err = fmt.Errorf("unreadable response: %.200s", body)
	}
	done(rateLimited(err, response) || strings.Contains(response.Message, "rate limit"), err != nil)
	if err != nil {
		return gqlResponse{}, err
	}
	if raw, ok := response.Data["rateLimit"]; ok {
		var rl struct{ Cost int64 }
		if json.Unmarshal(raw, &rl) == nil {
			c.cost.Add(rl.Cost)
		}
	}
	if response.Data == nil {
		if response.Message != "" {
			return response, fmt.Errorf("%s", response.Message)
		}
		if len(response.Errors) > 0 {
			return response, fmt.Errorf("%s: %s", response.Errors[0].Type, response.Errors[0].Message)
		}
		return response, fmt.Errorf("no data: %.200s", body)
	}
	return response, nil
}

func rateLimited(err error, response gqlResponse) bool {
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "rate limit") {
		return true
	}
	for _, e := range response.Errors {
		if e.Type == "RATE_LIMITED" {
			return true
		}
	}
	return false
}

// query retries one request until it returns data. Rate limits are waited out
// (the net layer sleeps until GitHub allows the next request) and don't count
// as attempts.
func (c *collector) query(selection, fragments string, attempts int) (gqlResponse, error) {
	var lastErr error
	for failures, limited := 0, 0; failures < attempts && limited < 200; {
		response, err := c.graphql(selection, fragments)
		if rateLimited(err, response) {
			limited++
			log.Printf("rate limited (%.60v), waiting", err)
			time.Sleep(5 * time.Second) // the net layer adds the wait GitHub asked for
			continue
		}
		if err == nil {
			return response, nil
		}
		lastErr = err
		failures++
		if failures < attempts {
			time.Sleep(retryDelay * time.Duration(failures) / 4)
		}
	}
	return gqlResponse{}, lastErr
}

// searchCohort lists the users the search finds, most-followed first, up to max.
func (c *collector) searchCohort(q string, max int) ([]Profile, int, int, error) {
	users := []Profile{}
	seen := map[string]bool{}
	total, minFollowers := 0, -1
	for len(users) < max {
		followerFilter := ""
		if minFollowers >= 0 {
			followerFilter = fmt.Sprintf(" followers:<%d", minFollowers)
		}
		search := fmt.Sprintf("%s%s sort:followers-desc", q, followerFilter)
		after, consumed, added := "", 0, 0
		for consumed < maxPerQuery && len(users) < max {
			afterArg := ""
			if after != "" {
				afterArg = fmt.Sprintf(`, after: "%s"`, after)
			}
			sel := fmt.Sprintf(`search(type: USER, query: %s, first: %d%s) {
  userCount
  edges { cursor node { __typename ... on User { login name avatarUrl company location followers { totalCount } } } }
}`, quote(search), min(searchPageSize, max-len(users)), afterArg)
			response, err := c.query(sel, "", maxRetryCount)
			if err != nil {
				return nil, 0, 0, fmt.Errorf("user search failed: %v", err)
			}
			var result struct {
				UserCount int
				Edges     []struct {
					Cursor string
					Node   struct {
						Typename  string `json:"__typename"`
						Login     string
						Name      string
						AvatarURL string
						Company   string
						Location  string
						Followers struct{ TotalCount int }
					}
				}
			}
			if err := json.Unmarshal(response.Data["search"], &result); err != nil {
				return nil, 0, 0, err
			}
			if minFollowers < 0 {
				total = result.UserCount
			}
			if len(result.Edges) == 0 {
				break
			}
			for _, edge := range result.Edges {
				after = edge.Cursor
				consumed++
				n := edge.Node
				minFollowers = n.Followers.TotalCount
				if n.Typename != "User" || n.Login == "" || seen[n.Login] {
					continue
				}
				seen[n.Login] = true
				if isOptedOut(n.Login) { // left out before anything about them is kept
					continue
				}
				users = append(users, Profile{
					Login:     n.Login,
					Name:      n.Name,
					Avatar:    n.AvatarURL,
					Company:   n.Company,
					Location:  n.Location,
					Followers: n.Followers.TotalCount,
				})
				added++
			}
			log.Printf("Found %d users", len(users))
		}
		if consumed < maxPerQuery || added == 0 {
			break // the search ran out of users
		}
	}
	return users, total, minFollowers, nil
}

// detailFragment loads everything about a user except merged PRs.
const detailFragment = `fragment D on User {
  repositories(first: 100, ownerAffiliations: OWNER, privacy: PUBLIC, isFork: false, orderBy: {field: STARGAZERS, direction: DESC}) { nodes { stargazerCount } }
  contributionsCollection {
    totalCommitContributions
    totalPullRequestContributions
    totalPullRequestReviewContributions
    totalIssueContributions
    restrictedContributionsCount
    totalRepositoriesWithContributedCommits
    contributionCalendar { totalContributions weeks { contributionDays { contributionCount contributionLevel weekday } } }
    commitContributionsByRepository(maxRepositories: 100) { contributions { totalCount } repository { nameWithOwner stargazerCount isPrivate primaryLanguage { name } } }
  }
}`

type detail struct {
	Repositories struct {
		Nodes []struct{ StargazerCount int }
	}
	ContributionsCollection struct {
		TotalCommitContributions                int
		TotalPullRequestContributions           int
		TotalPullRequestReviewContributions     int
		TotalIssueContributions                 int
		RestrictedContributionsCount            int
		TotalRepositoriesWithContributedCommits int
		ContributionCalendar                    struct {
			TotalContributions int
			Weeks              []struct {
				ContributionDays []struct {
					ContributionCount int
					ContributionLevel string
					Weekday           int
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
}

// detailParts split detailFragment for a user GitHub can't return in one query.
var detailParts = []string{
	`fragment D on User { repositories(first: 100, ownerAffiliations: OWNER, privacy: PUBLIC, isFork: false, orderBy: {field: STARGAZERS, direction: DESC}) { nodes { stargazerCount } } }`,
	`fragment D on User { contributionsCollection { totalCommitContributions totalPullRequestContributions totalPullRequestReviewContributions totalIssueContributions restrictedContributionsCount } }`,
	`fragment D on User { contributionsCollection { totalRepositoriesWithContributedCommits } }`,
	`fragment D on User { contributionsCollection { contributionCalendar { totalContributions weeks { contributionDays { contributionCount contributionLevel weekday } } } } }`,
	`fragment D on User { contributionsCollection { commitContributionsByRepository(maxRepositories: 100) { contributions { totalCount } repository { nameWithOwner stargazerCount isPrivate primaryLanguage { name } } } } }`,
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// details loads a batch of users, returning the ones that loaded and the
// ones GitHub reported missing (renamed or deleted since the search).
func (c *collector) details(logins []string, attempts int, fragment string) (map[string]json.RawMessage, map[string]bool, error) {
	parts := []string{}
	for i, login := range logins {
		parts = append(parts, fmt.Sprintf("u%d: user(login: %s) { ...D }", i, quote(login)))
	}
	response, err := c.query(strings.Join(parts, " "), fragment, attempts)
	if err != nil {
		return nil, nil, err
	}
	loaded, missing := map[string]json.RawMessage{}, map[string]bool{}
	for i, login := range logins {
		raw := response.Data[fmt.Sprintf("u%d", i)]
		if len(raw) > 0 && string(raw) != "null" {
			loaded[login] = raw
			continue
		}
		for _, e := range response.Errors {
			if e.Type == "NOT_FOUND" && len(e.Path) > 0 && e.Path[0] == fmt.Sprintf("u%d", i) {
				missing[login] = true
			}
		}
	}
	return loaded, missing, nil
}

// loadDetails loads a batch, splitting it on failure down to one user, then
// loading that user's fields in parts. Users that never load are returned as
// skipped.
func (c *collector) loadDetails(logins []string, out map[string]*detail, lock *sync.Mutex) (skipped []string) {
	attempts := 3
	if len(logins) == 1 {
		attempts = maxAttempts
	}
	loaded, missing, err := c.details(logins, attempts, detailFragment)
	if err == nil {
		retry := []string{}
		for _, login := range logins {
			if raw, ok := loaded[login]; ok {
				d := &detail{}
				if err := json.Unmarshal(raw, d); err != nil {
					retry = append(retry, login)
					continue
				}
				lock.Lock()
				out[login] = d
				lock.Unlock()
			} else if missing[login] {
				log.Printf("Skipping %s: no longer exists", login)
				skipped = append(skipped, login)
			} else {
				retry = append(retry, login)
			}
		}
		for _, login := range retry {
			skipped = append(skipped, c.loadDetails([]string{login}, out, lock)...)
		}
		return skipped
	}
	if len(logins) > 1 {
		log.Printf("Batch of %d failed (%v), splitting", len(logins), err)
		half := len(logins) / 2
		return append(c.loadDetails(logins[:half], out, lock), c.loadDetails(logins[half:], out, lock)...)
	}
	login := logins[0]
	log.Printf("Loading %s in parts (%v)", login, err)
	merged := map[string]interface{}{}
	collection := map[string]interface{}{}
	for _, part := range detailParts {
		loaded, _, err := c.details(logins, maxAttempts, part)
		if err != nil || loaded[login] == nil {
			log.Printf("Skipping %s: GitHub could not return this user's data (%v)", login, err)
			return []string{login}
		}
		var fields map[string]json.RawMessage
		json.Unmarshal(loaded[login], &fields)
		for k, v := range fields {
			if k == "contributionsCollection" {
				var cc map[string]interface{}
				json.Unmarshal(v, &cc)
				for ck, cv := range cc {
					collection[ck] = cv
				}
			} else {
				merged[k] = v
			}
		}
	}
	merged["contributionsCollection"] = collection
	raw, _ := json.Marshal(merged)
	d := &detail{}
	if err := json.Unmarshal(raw, d); err != nil {
		return []string{login}
	}
	lock.Lock()
	out[login] = d
	lock.Unlock()
	return nil
}

// mergedCounts counts each user's public PRs merged since the date, with one
// issueCount-only search per user, many per query.
func (c *collector) mergedCounts(logins []string, since time.Time, out map[string]int, lock *sync.Mutex) {
	parts := []string{}
	for i, login := range logins {
		q := fmt.Sprintf("author:%s is:pr is:merged is:public merged:>=%s", login, since.Format("2006-01-02"))
		parts = append(parts, fmt.Sprintf("m%d: search(type: ISSUE, query: %s, first: 0) { issueCount }", i, quote(q)))
	}
	attempts := 3
	if len(logins) == 1 {
		attempts = maxAttempts
	}
	response, err := c.query(strings.Join(parts, " "), "", attempts)
	if err != nil {
		if len(logins) > 1 {
			half := len(logins) / 2
			c.mergedCounts(logins[:half], since, out, lock)
			c.mergedCounts(logins[half:], since, out, lock)
		} else {
			log.Printf("Could not count %s's merged PRs: %v", logins[0], err)
		}
		return
	}
	retry := []string{}
	for i, login := range logins {
		var result *struct{ IssueCount int }
		if raw := response.Data[fmt.Sprintf("m%d", i)]; len(raw) > 0 {
			json.Unmarshal(raw, &result)
		}
		if result == nil {
			retry = append(retry, login)
			continue
		}
		lock.Lock()
		out[login] = result.IssueCount
		lock.Unlock()
	}
	if len(retry) > 0 && len(logins) > 1 {
		for _, login := range retry {
			c.mergedCounts([]string{login}, since, out, lock)
		}
	} else if len(retry) > 0 {
		log.Printf("Could not count %s's merged PRs", retry[0])
	}
}

// parallel runs work over batches of items with the given number of workers.
func parallel(items []string, size, workers int, label string, work func([]string)) {
	batches := [][]string{}
	for i := 0; i < len(items); i += size {
		batches = append(batches, items[i:min(i+size, len(items))])
	}
	jobs := make(chan []string)
	var wg sync.WaitGroup
	var done atomic.Int64
	start := time.Now()
	for w := 0; w < max(1, workers); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for batch := range jobs {
				work(batch)
				n := done.Add(int64(len(batch)))
				if n%100 < int64(len(batch)) || int(n) == len(items) {
					log.Printf("%s: %d/%d (%v)", label, n, len(items), time.Since(start).Round(time.Second))
				}
			}
		}()
	}
	for _, b := range batches {
		jobs <- b
	}
	close(jobs)
	wg.Wait()
}

// CollectProfiles finds up to max users matching q (most-followed first) and
// loads every metric of each, with no caps.
func (client HTTPGithubClient) CollectProfiles(q string, max int, workers int) (Collection, error) {
	start := time.Now()
	c := &collector{client: client}
	users, total, minFollowers, err := c.searchCohort(q, max)
	if err != nil {
		return Collection{}, err
	}
	// contributionsCollection's default window: the year up to now
	since := time.Now().UTC().AddDate(-1, 0, 0)
	logins := make([]string, len(users))
	for i, u := range users {
		logins[i] = u.Login
	}

	details := map[string]*detail{}
	skipped := []string{}
	var lock sync.Mutex
	parallel(logins, detailBatchSize, workers, "Details", func(batch []string) {
		s := c.loadDetails(batch, details, &lock)
		lock.Lock()
		skipped = append(skipped, s...)
		lock.Unlock()
	})
	if len(skipped) > max/20+maxSkipped {
		return Collection{}, fmt.Errorf("skipped too many users (%d): %v", len(skipped), skipped)
	}

	loaded := []string{}
	for _, login := range logins {
		if details[login] != nil {
			loaded = append(loaded, login)
		}
	}
	merged := map[string]int{}
	parallel(loaded, mergedBatchSize, workers, "Merged PRs", func(batch []string) {
		c.mergedCounts(batch, since, merged, &lock)
	})

	profiles := []Profile{}
	for _, u := range users {
		d := details[u.Login]
		if d == nil {
			continue
		}
		u.Merged, u.MergedKnown = merged[u.Login]
		fill(&u, d)
		profiles = append(profiles, u)
	}
	skippedOut := []string{}
	for _, s := range skipped {
		if !isOptedOut(s) {
			skippedOut = append(skippedOut, s)
		}
	}
	return Collection{
		Since:          since,
		TotalUserCount: total,
		MinFollowers:   minFollowers,
		Users:          profiles,
		Skipped:        skippedOut,
		Stats: CollectStats{
			Queries: c.queries.Load(),
			Cost:    c.cost.Load(),
			Seconds: time.Since(start).Seconds(),
		},
	}, nil
}

var levelOf = map[string]byte{
	"NONE":            '0',
	"FIRST_QUARTILE":  '1',
	"SECOND_QUARTILE": '2',
	"THIRD_QUARTILE":  '3',
	"FOURTH_QUARTILE": '4',
}

const calendarWeeks = 53

// fill derives the profile's metrics from its detail query.
func fill(p *Profile, d *detail) {
	cc := d.ContributionsCollection
	p.Commits = cc.TotalCommitContributions
	p.PRs = cc.TotalPullRequestContributions
	p.Reviews = cc.TotalPullRequestReviewContributions
	p.Issues = cc.TotalIssueContributions
	p.Private = cc.RestrictedContributionsCount
	p.Repos = cc.TotalRepositoriesWithContributedCommits
	p.Contributions = cc.ContributionCalendar.TotalContributions
	for _, r := range d.Repositories.Nodes {
		p.Stars += r.StargazerCount
	}

	// Public repositories only: the token's own access must not leak private names.
	langCommits := map[string]int{}
	repos := []Repo{}
	for _, r := range cc.CommitContributionsByRepository {
		if r.Repository.IsPrivate {
			continue
		}
		lang := "Other"
		if r.Repository.PrimaryLanguage != nil && r.Repository.PrimaryLanguage.Name != "" {
			lang = r.Repository.PrimaryLanguage.Name
			langCommits[lang] += r.Contributions.TotalCount
		}
		p.Reach += r.Repository.StargazerCount
		repos = append(repos, Repo{Name: r.Repository.NameWithOwner, Stars: r.Repository.StargazerCount, Commits: r.Contributions.TotalCount, Lang: lang})
	}
	sort.SliceStable(repos, func(i, j int) bool { return repos[i].Commits > repos[j].Commits })
	if len(repos) > 0 && p.Commits > 0 {
		p.Focus = float64(int(float64(repos[0].Commits)/float64(p.Commits)*1000+0.5)) / 1000
		if p.Focus > 1 {
			p.Focus = 1
		}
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

	// The calendar as a Sunday-first grid of the last 53 weeks; days after
	// today and before the window stay at level 0.
	weeks := cc.ContributionCalendar.Weeks
	if len(weeks) > calendarWeeks {
		weeks = weeks[len(weeks)-calendarWeeks:]
	}
	offset := calendarWeeks - len(weeks)
	days := []byte(strings.Repeat("0", calendarWeeks*7))
	p.Weeks = make([]int, calendarWeeks)
	run := 0
	for w, week := range weeks {
		for _, day := range week.ContributionDays {
			if l, ok := levelOf[day.ContributionLevel]; ok && day.Weekday >= 0 && day.Weekday < 7 {
				days[(offset+w)*7+day.Weekday] = l
			}
			p.Weeks[offset+w] += day.ContributionCount
			if day.ContributionCount > 0 {
				p.ActiveDays++
				run++
				p.Streak = max(p.Streak, run)
			} else {
				run = 0
			}
		}
	}
	p.Days = string(days)
}
