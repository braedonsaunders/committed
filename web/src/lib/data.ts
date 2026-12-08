export type Repo = { name: string; stars: number; commits: number; lang: string };

export type User = {
	login: string;
	name: string | null;
	avatar: string | null;
	company: string;
	followers: number;
	langs: string[];
	commits: number;
	prs: number;
	merged: number;
	reviews: number;
	issues: number;
	private: number;
	repos: number;
	reach: number;
	stars: number;
	activeDays: number;
	streak: number;
	focus: number;
	topRepos: Repo[];
	weeks: number[];
	days: string;
	real?: boolean;
};

export type Location = {
	slug: string;
	name: string;
	kind: 'world' | 'country' | 'region' | 'city';
	parent: string | null;
	flag: string;
	generated: string;
	cohort: number;
	minFollowers: number;
	preview?: boolean;
	users: User[];
};

export type LocationSummary = Omit<Location, 'users' | 'generated'> & {
	commits: number;
	merged: number;
	leader: { login: string; name: string | null; avatar: string | null; weeks: number[] };
};

export type MetricKey =
	| 'score'
	| 'commits'
	| 'merged'
	| 'reviews'
	| 'reach'
	| 'repos'
	| 'activeDays'
	| 'stars'
	| 'prs'
	| 'issues'
	| 'private'
	| 'followers';

export type Metric = {
	key: MetricKey;
	label: string;
	short: string;
	unit: string;
	hint: string;
	hue: string; // accent colour while this metric leads
};

export const METRICS: Metric[] = [
	{ key: 'score', label: 'Score', short: 'Score', unit: 'score', hint: 'A blend of every metric, ranked against this location. Tune the recipe.', hue: '#10b981' },
	{ key: 'commits', label: 'Commits', short: 'Commits', unit: 'commits', hint: 'Public commits over the last year. No caps.', hue: '#16a34a' },
	{ key: 'merged', label: 'Merged PRs', short: 'Merged', unit: 'merged PRs', hint: 'Pull requests that landed, in any public repository.', hue: '#7c3aed' },
	{ key: 'reviews', label: 'Reviews', short: 'Reviews', unit: 'reviews', hint: 'Pull request reviews given to others.', hue: '#d97706' },
	{ key: 'reach', label: 'Reach', short: 'Reach', unit: 'stars reached', hint: 'Combined stars of the repositories they committed to. Working on what people use.', hue: '#0284c7' },
	{ key: 'repos', label: 'Repos', short: 'Repos', unit: 'repos', hint: 'Distinct repositories they committed to.', hue: '#db2777' },
	{ key: 'activeDays', label: 'Active days', short: 'Days', unit: 'active days', hint: 'Days with at least one contribution, out of 365.', hue: '#0d9488' },
	{ key: 'stars', label: 'Stars earned', short: 'Stars', unit: 'stars', hint: 'Stars on repositories they own.', hue: '#ca8a04' },
	{ key: 'prs', label: 'PRs opened', short: 'PRs', unit: 'PRs', hint: 'Pull requests opened, merged or not.', hue: '#9333ea' },
	{ key: 'issues', label: 'Issues', short: 'Issues', unit: 'issues', hint: 'Issues opened.', hue: '#ea580c' },
	{ key: 'private', label: 'Private', short: 'Private', unit: 'private', hint: 'Contributions to private repositories (GitHub only gives a total).', hue: '#64748b' },
	{ key: 'followers', label: 'Followers', short: 'Followers', unit: 'followers', hint: 'GitHub followers.', hue: '#c026d3' }
];

export const PRIMARY: MetricKey[] = ['score', 'commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays'];
export const MORE: MetricKey[] = ['stars', 'prs', 'issues', 'private', 'followers'];
export const metric = (k: MetricKey) => METRICS.find((m) => m.key === k)!;

export type ScoreInput = Exclude<MetricKey, 'score'>;
export type Recipe = { id: string; label: string; blurb: string; weights: Partial<Record<ScoreInput, number>> };

export const SCORE_INPUTS: ScoreInput[] = ['commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars'];

export const RECIPES: Recipe[] = [
	{ id: 'balanced', label: 'Balanced', blurb: 'A bit of everything', weights: { commits: 22, merged: 20, reviews: 12, reach: 18, repos: 10, activeDays: 12, stars: 6 } },
	{ id: 'shipper', label: 'Shipper', blurb: 'Volume and consistency', weights: { commits: 45, merged: 25, activeDays: 30 } },
	{ id: 'collaborator', label: 'Collaborator', blurb: 'Reviews, merges, many repos', weights: { merged: 30, reviews: 40, repos: 30 } },
	{ id: 'impact', label: 'Impact', blurb: 'Work people depend on', weights: { reach: 45, stars: 25, merged: 20, commits: 10 } }
];

export type Ranked = User & {
	score: number;
	pct: Record<ScoreInput, number>;
	rank: number;
	commitRank: number;
	farm: boolean;
};

/** Percentile of each user on each metric within the cohort (0..1, ties share). */
export function percentiles(users: User[]): Map<string, Record<ScoreInput, number>> {
	const out = new Map<string, Record<ScoreInput, number>>();
	for (const u of users) out.set(u.login, {} as Record<ScoreInput, number>);
	const keys: ScoreInput[] = ['commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars', 'prs', 'issues', 'private', 'followers'];
	const n = users.length;
	for (const k of keys) {
		const sorted = [...users].sort((a, b) => a[k] - b[k]);
		let i = 0;
		while (i < n) {
			let j = i;
			while (j + 1 < n && sorted[j + 1][k] === sorted[i][k]) j++;
			const p = n > 1 ? (i + j) / 2 / (n - 1) : 1;
			for (let t = i; t <= j; t++) out.get(sorted[t].login)![k] = p;
			i = j + 1;
		}
	}
	return out;
}

/** A single repo with nearly every commit and no audience: the commit-farm pattern. */
export const isFarm = (u: User) => u.focus >= 0.9 && (u.topRepos[0]?.stars ?? 0) < 5 && u.commits > 5000;

export function rank(users: User[], pct: Map<string, Record<ScoreInput, number>>, weights: Partial<Record<ScoreInput, number>>, by: MetricKey): Ranked[] {
	const total = Object.values(weights).reduce((a, b) => a + (b ?? 0), 0) || 1;
	const commitOrder = [...users].sort((a, b) => b.commits - a.commits);
	const commitRank = new Map(commitOrder.map((u, i) => [u.login, i + 1]));
	const rows: Ranked[] = users.map((u) => {
		const p = pct.get(u.login)!;
		let s = 0;
		for (const [k, w] of Object.entries(weights)) s += (w ?? 0) * p[k as ScoreInput];
		return { ...u, pct: p, score: (100 * s) / total, rank: 0, commitRank: commitRank.get(u.login)!, farm: isFarm(u) };
	});
	rows.sort((a, b) => (b[by] as number) - (a[by] as number) || b.followers - a.followers);
	rows.forEach((r, i) => (r.rank = i + 1));
	return rows;
}

export function fmt(n: number, key?: MetricKey): string {
	if (key === 'score') return n.toFixed(1);
	if (n >= 1_000_000) return (n / 1_000_000).toFixed(n >= 10_000_000 ? 0 : 1) + 'M';
	if (n >= 100_000) return Math.round(n / 1000) + 'k';
	return Math.round(n).toLocaleString('en-US');
}
export const full = (n: number) => Math.round(n).toLocaleString('en-US');

export const LANG_COLORS: Record<string, string> = {
	TypeScript: '#3178c6', JavaScript: '#f1e05a', Rust: '#dea584', Go: '#00add8', Python: '#3572a5', Swift: '#f05138',
	Kotlin: '#a97bff', 'C++': '#f34b7d', Ruby: '#cc342d', Zig: '#ec915c', Elixir: '#6e4a7e', Java: '#b07219', C: '#8b8b8b',
	Haskell: '#5e5086', Lua: '#4f5bd5', Dart: '#00b4ab', OCaml: '#ef7a08', 'C#': '#178600', PHP: '#7a86b8', Other: '#6b7280'
};
export const langColor = (l: string) => LANG_COLORS[l] ?? '#6b7280';
