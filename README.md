# committed

**[committed.top](https://committed.top)** ranks the most active GitHub developers in every country and city, using no caps and showing every metric.

It's a fork of [committers.top](https://github.com/ashkulz/committers.top) by Ashish Kulkarni (MIT). That project now drops anyone over its yearly activity limits. committed takes a different approach: it keeps everyone and gives you more ways to read the numbers.

- **Every metric, as its own leaderboard:** commits, merged PRs, reviews, reach (stars of the repos you commit to), repos, active days, stars, PRs opened, issues, private contributions and followers.
- **A blended score.** Each metric becomes a percentile within the place, and the score is a weighted average of those percentiles. High volume alone doesn't put you on top. You can switch recipes (Balanced, Shipper, Collaborator, Impact) or tune the weights yourself.
- **Labels instead of removal.** Accounts with nearly all their commits in one starless repository are labelled *single repo*, and a switch can hide them. The same rule applies to everyone.
- **A profile page for each developer.** It shows their year, their placements, a share card and a README badge.

## Don't want to be listed?

Open an issue titled **[Remove me](https://github.com/braedonsaunders/committed/issues/new?title=Remove%20me)** from the account you want removed. It is added to [`optout.txt`](optout.txt) and comes off every page at the next refresh.

## How it works

| Part | What it does |
| --- | --- |
| `main.go`, `github/`, `top/` | The Go collector. For each preset location it finds the most-followed users (1,000, or about one per 275 users in bigger communities) and reads their last 12 months of public activity from GitHub's GraphQL API. |
| `scripts/daemon.sh` | Keeps every preset fresh (see below). Output goes to `data/raw/` and is never committed. |
| `scripts/collect.sh` | The original one-shot collector: one full query per user per place. Kept for single runs. |
| `web/scripts/assemble.mjs` | Computes the percentiles, scores and ranks, then writes the JSON files the site reads into `web/static/data/`. |
| `web/` | The site: SvelteKit on Vercel. Each place's main leaderboard is prerendered. Metric pages, profiles and share cards render on demand and are cached. |
| `web/scripts/deploy.sh` | Runs assemble, build and a prebuilt deploy to production. |
| `.github/workflows/collect.yml` | Production: every two hours, restores the store, runs the daemon for ~100 minutes, snapshots the store and publishes the site's data. |
| `scripts/state.sh` | Moves the store between those runs as assets on the `collector-state` release (all public data). |
| `scripts/publish-data.sh` | Assembles the site's data, uploads it to the `site-data` release and commits `web/data.json` pointing at it. That commit is what Vercel builds; `web/scripts/fetch-data.sh` downloads the data during the build. |

```sh
export GITHUB_TOKEN=...            # a token with no scopes; everything read is public
scripts/daemon.sh                  # or --places canada,malta --once for a single pass
cd web && pnpm install
pnpm dev                           # local site with the collected data
scripts/deploy.sh                  # publish
```

`go run . --list-presets` lists the locations.

### Production

Nothing runs on a server. `.github/workflows/collect.yml` runs every two hours: it pulls the newest store snapshot (`scripts/state.sh pull`), runs `collector --daemon --for 100m`, which refreshes whoever is most out of date, finishes what's in flight and writes every place file, then pushes a new snapshot (keeping the last three; a run whose store shrank refuses to push). At most every six hours, `scripts/publish-data.sh` publishes the assembled data and commits a pointer to it, and Vercel's Git integration builds that commit (the project's root directory is `web/`; commits that don't touch `web/` are skipped). The only secret is `COLLECTOR_TOKEN`, a GitHub token for the collector (the workflow's own token gets a fifth of the rate limit). Run it by hand from the Actions tab with a different number of minutes if you need to. `web/scripts/deploy.sh` still deploys straight from a local checkout.

### Collecting cheaply

GitHub's real limit isn't rate-limit points (a place costs about 260 of 5,000 an hour). It's a [secondary limit](https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api#secondary-rate-limits) of roughly 60 seconds of server time per minute, which GitHub says to estimate by response time. Parallel lanes only trip it. So the daemon is built around spending that time well:

- **Month buckets.** The window is the current calendar month and the 11 before it. Each user is stored once in `data/store/` as two collections: the 11 closed months as one span, and this month so far. Closed months never change, so after one full fetch a user only needs small month-to-date refreshes. When a month begins each user is rebased once, and a place keeps serving the previous (now complete) window until its whole cohort is. Checked against GitHub: the buckets add up exactly to a single whole-window query.
- **One paced stream.** `github/governor.go` holds a concurrency limit the way TCP does: it grows while requests succeed and halves when GitHub throttles. It also spends from a refilling budget of response-seconds, which stands in for GitHub's compute-time cap; the budget grows until GitHub throttles, then settles below where that happened. Timeouts mean a request was too heavy, so they shrink batches instead of concurrency.
- **Refresh by activity.** Users active in the last 30 days refresh daily, others weekly. Cohorts (who lives where) are re-searched weekly.
- **Cost-aware batches.** Heavy committers are queried alone, light ones together, so requests don't hit GitHub's 10-second timeout and get retried.

A place's file is rewritten when every member covers the same window, so the site never mixes windows within a place. City and region presets live in `presets_cities.go`.

## License

MIT, like the upstream project. See [LICENSE](LICENSE).
