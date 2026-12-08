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
| `main.go`, `github/`, `top/` | The Go collector. For each preset location it finds the 1,000 most-followed users and reads their last 12 months of public activity from GitHub's GraphQL API. |
| `scripts/collect.sh` | Collects every preset. It is resumable, and you can run several copies side by side as parallel lanes. Output goes to `data/raw/` and is never committed. |
| `web/scripts/assemble.mjs` | Computes the percentiles, scores and ranks, then writes the JSON files the site reads into `web/static/data/`. |
| `web/` | The site: SvelteKit on Vercel. Each place's main leaderboard is prerendered. Metric pages, profiles and share cards render on demand and are cached. |
| `web/scripts/deploy.sh` | Runs assemble, build and a prebuilt deploy to production. |

```sh
export GITHUB_TOKEN=...            # a token with no scopes; everything read is public
scripts/collect.sh canada malta    # or no arguments for every preset
cd web && pnpm install
pnpm dev                           # local site with the collected data
scripts/deploy.sh                  # publish
```

`go run . --list-presets` lists the locations. City and region presets live in `presets_cities.go`.

## License

MIT, like the upstream project. See [LICENSE](LICENSE).
