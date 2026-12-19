// Turns the collector's raw per-location JSON (data/raw/*.json) into the files the site reads
// (web/static/data). Usage: node scripts/assemble.mjs [rawDir]
import { mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const rawDir = process.argv[2] ?? join(here, '..', '..', 'data', 'raw');
const out = join(here, '..', 'static', 'data');

const KEEP_BY_SCORE = 256; // the leaderboard
const KEEP_PER_METRIC = 50; // plus the top of every other ranking, so each tab is complete at the top
const METRICS = ['commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars', 'prs', 'issues', 'private', 'followers'];
const W = { commits: 22, merged: 20, reviews: 12, reach: 18, repos: 10, activeDays: 12, stars: 6 }; // the site's Balanced recipe
const TOTAL_W = Object.values(W).reduce((a, b) => a + b, 0);

// ---------- place metadata ----------
const REGION = new Intl.DisplayNames(['en'], { type: 'region' });
// retired codes share names with current ones (FX France, DD Germany, YU/CS Serbia, YD Yemen)
const RETIRED = new Set(['AN', 'BU', 'CS', 'DD', 'FX', 'NT', 'SU', 'TP', 'YD', 'YU', 'ZR', 'QO', 'EU', 'UN', 'EZ', 'VD']);
const CODE_BY_NAME = new Map();
for (let a = 65; a <= 90; a++)
	for (let b = 65; b <= 90; b++) {
		const code = String.fromCharCode(a, b);
		if (RETIRED.has(code)) continue;
		try {
			const name = REGION.of(code);
			if (name && name !== code && !CODE_BY_NAME.has(name.toLowerCase())) CODE_BY_NAME.set(name.toLowerCase(), code);
		} catch {}
	}
const CODE_OVERRIDES = {
	'united kingdom': 'GB', 'republic of korea': 'KR', 'republic of the congo': 'CG', 'democratic republic of the congo': 'CD',
	'ivory coast': 'CI', 'the bahamas': 'BS', macau: 'MO', 'hong kong': 'HK', palestine: 'PS', kosovo: 'XK', 'north macedonia': 'MK',
	'czech republic': 'CZ', turkey: 'TR', myanmar: 'MM', 'united arab emirates': 'AE', 'united states': 'US', 'bosnia and herzegovina': 'BA'
};
const PLACES = {
	kurdistan: { kind: 'region', parent: null },
	basque_country: { kind: 'region', parent: 'Spain' },
	ontario: { kind: 'region', parent: 'Canada' },
	british_columbia: { kind: 'region', parent: 'Canada' },
	quebec_province: { kind: 'region', parent: 'Canada' },
	toronto: { kind: 'city', parent: 'Ontario' },
	ottawa: { kind: 'city', parent: 'Ontario' },
	waterloo: { kind: 'city', parent: 'Ontario' },
	vancouver: { kind: 'city', parent: 'British Columbia' },
	montreal: { kind: 'city', parent: 'Québec' },
	calgary: { kind: 'city', parent: 'Canada' },
	san_francisco: { kind: 'city', parent: 'United States' },
	new_york: { kind: 'city', parent: 'United States' },
	seattle: { kind: 'city', parent: 'United States' },
	london: { kind: 'city', parent: 'United Kingdom' },
	berlin: { kind: 'city', parent: 'Germany' },
	paris: { kind: 'city', parent: 'France' },
	amsterdam: { kind: 'city', parent: 'Netherlands' },
	bangalore: { kind: 'city', parent: 'India' },
	tokyo: { kind: 'city', parent: 'Japan' },
	sydney: { kind: 'city', parent: 'Australia' }
};
const flagOf = (title, parent = null) => {
	if (title === 'Worldwide') return '🌐';
	if (parent) return flagOf(parent === 'Ontario' || parent === 'British Columbia' || parent === 'Québec' ? 'Canada' : parent);
	const code = CODE_OVERRIDES[title.toLowerCase()] ?? CODE_BY_NAME.get(title.toLowerCase());
	return code ? String.fromCodePoint(...[...code].map((c) => 0x1f1e6 + c.charCodeAt(0) - 65)) : '📍';
};

// ---------- maths, same as the site ----------
function percentiles(users) {
	const pct = new Map(users.map((u) => [u.login, {}]));
	const n = users.length;
	for (const k of METRICS) {
		const sorted = [...users].sort((a, b) => a[k] - b[k]);
		for (let i = 0; i < n; ) {
			let j = i;
			while (j + 1 < n && sorted[j + 1][k] === sorted[i][k]) j++;
			const p = n > 1 ? (i + j) / 2 / (n - 1) : 1;
			for (let t = i; t <= j; t++) pct.get(sorted[t].login)[k] = Math.round(p * 1000) / 1000;
			i = j + 1;
		}
	}
	return pct;
}

function toUser(r) {
	return {
		login: r.login,
		name: r.name || null,
		avatar: r.avatar || null,
		company: (r.company || '').trim(),
		followers: r.followers,
		langs: r.langs ?? [],
		commits: r.commits,
		prs: r.prs,
		merged: r.merged,
		reviews: r.reviews,
		issues: r.issues,
		private: r.private,
		repos: r.repos,
		reach: r.reach,
		stars: r.stars,
		activeDays: r.activeDays,
		streak: r.streak,
		focus: r.focus,
		topRepos: r.topRepos ?? [],
		weeks: r.weeks,
		days: r.days
	};
}

// ---------- assemble ----------
// people who asked not to be listed (optout.txt at the repo root)
const OPTOUT = new Set(
	readFileSync(join(here, '..', '..', 'optout.txt'), 'utf8')
		.split('\n')
		.map((l) => l.replace(/#.*/, '').trim().toLowerCase())
		.filter(Boolean)
);
const files = readdirSync(rawDir).filter((f) => f.endsWith('.json'));
if (!files.length) throw new Error(`no raw data in ${rawDir}`);
rmSync(out, { recursive: true, force: true });
mkdirSync(join(out, 'u'), { recursive: true });
mkdirSync(join(out, 'days'), { recursive: true });

const people = new Map();
const index = [];
let newest = '';
// Worldwide is everyone the places found, not a search of its own: GitHub can't sort an
// unfiltered user search by followers, so that search returned arbitrary accounts
const everyone = new Map();
for (const f of files.sort()) {
	const slug = f.replace(/\.json$/, '');
	if (slug === 'worldwide') continue;
	const raw = JSON.parse(readFileSync(join(rawDir, f), 'utf8'));
	for (const u of raw.users) if (u.login && !everyone.has(u.login.toLowerCase())) everyone.set(u.login.toLowerCase(), u);
	place(slug, raw);
}
const world = [...everyone.values()];
place('worldwide', {
	title: 'Worldwide', users: world, generated: newest, consider: world.length, totalUserCount: world.length,
	minFollowers: world.reduce((m, u) => Math.min(m, u.followers), Infinity)
});

function place(slug, raw) {
	const name = raw.title;
	const kind = slug === 'worldwide' ? 'world' : (PLACES[slug]?.kind ?? 'country');
	const parent = PLACES[slug]?.parent ?? null;
	const users = raw.users.map(toUser).filter((u) => u.login && !OPTOUT.has(u.login.toLowerCase()));
	if (!users.length) return;
	if (raw.generated > newest) newest = raw.generated;

	const pct = percentiles(users);
	const score = new Map(users.map((u) => [u.login, Object.entries(W).reduce((s, [k, w]) => s + w * pct.get(u.login)[k], 0) * (100 / TOTAL_W)]));
	const ranks = new Map(users.map((u) => [u.login, {}]));
	for (const k of [...METRICS, 'score']) {
		const val = (u) => (k === 'score' ? score.get(u.login) : u[k]);
		[...users].sort((a, b) => val(b) - val(a) || b.followers - a.followers).forEach((u, i) => (ranks.get(u.login)[k] = i + 1));
	}

	const keep = new Set();
	for (const u of users) {
		const r = ranks.get(u.login);
		if (r.score <= KEEP_BY_SCORE || METRICS.some((k) => r[k] <= KEEP_PER_METRIC)) keep.add(u.login);
	}
	const kept = users.filter((u) => keep.has(u.login)).sort((a, b) => ranks.get(a.login).score - ranks.get(b.login).score);

	writeFileSync(
		join(out, `${slug}.json`),
		JSON.stringify({
			slug, name, kind, parent, flag: flagOf(name, parent), generated: raw.generated,
			cohort: Math.min(raw.consider, raw.totalUserCount), totalUsers: raw.totalUserCount, minFollowers: raw.minFollowers, preview: false,
			// percentiles against the whole cohort, so the site's score matches what's stored here
			users: kept.map(({ days, ...u }) => ({ ...u, pct: pct.get(u.login) }))
		})
	);
	writeFileSync(join(out, 'days', `${slug}.json`), JSON.stringify(Object.fromEntries(kept.map((u) => [u.login, u.days]))));

	for (const u of kept) {
		const key = u.login.toLowerCase();
		if (!people.has(key)) people.set(key, { user: u, placements: [] });
		people.get(key).placements.push({
			slug, name, flag: flagOf(name, parent), kind, of: users.length,
			score: Math.round(score.get(u.login) * 10) / 10, ranks: ranks.get(u.login)
		});
	}

	const leader = kept[0];
	index.push({
		slug, name, kind, parent, flag: flagOf(name, parent),
		cohort: Math.min(raw.consider, raw.totalUserCount), minFollowers: raw.minFollowers,
		commits: users.reduce((a, u) => a + u.commits, 0),
		merged: users.reduce((a, u) => a + u.merged, 0),
		leader: { login: leader.login, name: leader.name, avatar: leader.avatar, weeks: leader.weeks }
	});
}

const shards = new Map();
for (const [key, rec] of people) {
	rec.placements.sort((a, b) => a.ranks.score / a.of - b.ranks.score / b.of);
	const shard = key.slice(0, 2).padEnd(2, '_');
	if (!shards.has(shard)) shards.set(shard, {});
	shards.get(shard)[key] = { generated: newest, preview: false, ...rec };
}
for (const [shard, profiles] of shards) writeFileSync(join(out, 'u', `${shard}.json`), JSON.stringify(profiles));
writeFileSync(join(out, 'u', 'index.json'), JSON.stringify([...people.keys()].sort()));
// countries by size of their developer community, world first
index.sort((a, b) => (a.kind === 'world' ? -1 : b.kind === 'world' ? 1 : b.commits - a.commits));
writeFileSync(join(out, 'locations.json'), JSON.stringify({ generated: newest, preview: false, locations: index }));
console.log(`assembled ${index.length} locations and ${people.size} profiles from ${rawDir}`);
