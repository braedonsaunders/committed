// Generates believable preview data for the site until the collector writes real data.
// Everyone here is fictional except the one seeded real profile (scripts/seed/braedon.json).
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const out = join(here, '..', 'static', 'data');
mkdirSync(out, { recursive: true });

// ---------- seeded rng ----------
function mulberry32(a) {
	return () => {
		a |= 0;
		a = (a + 0x6d2b79f5) | 0;
		let t = Math.imul(a ^ (a >>> 15), 1 | a);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}
function hash(s) {
	let h = 2166136261;
	for (const c of s) h = Math.imul(h ^ c.charCodeAt(0), 16777619);
	return h >>> 0;
}
let rand = mulberry32(1);
const pick = (a) => a[Math.floor(rand() * a.length)];
const gauss = () => {
	let u = 0, v = 0;
	while (!u) u = rand();
	while (!v) v = rand();
	return Math.sqrt(-2 * Math.log(u)) * Math.cos(2 * Math.PI * v);
};
const lognormal = (median, sigma) => median * Math.exp(gauss() * sigma);
const clamp = (x, a, b) => Math.max(a, Math.min(b, x));

// ---------- locations ----------
const LOCATIONS = [
	{ slug: 'worldwide', name: 'Worldwide', kind: 'world', cohort: 1000, minFollowers: 4120, scale: 1.25, flag: '🌐' },
	{ slug: 'united_states', name: 'United States', kind: 'country', cohort: 1000, minFollowers: 1870, scale: 1.15, flag: '🇺🇸' },
	{ slug: 'india', name: 'India', kind: 'country', cohort: 1000, minFollowers: 1320, scale: 1.0, flag: '🇮🇳' },
	{ slug: 'germany', name: 'Germany', kind: 'country', cohort: 1000, minFollowers: 512, scale: 1.0, flag: '🇩🇪' },
	{ slug: 'united_kingdom', name: 'United Kingdom', kind: 'country', cohort: 1000, minFollowers: 498, scale: 1.0, flag: '🇬🇧' },
	{ slug: 'canada', name: 'Canada', kind: 'country', cohort: 1000, minFollowers: 236, scale: 0.95, flag: '🇨🇦', seed: true },
	{ slug: 'japan', name: 'Japan', kind: 'country', cohort: 1000, minFollowers: 402, scale: 1.0, flag: '🇯🇵' },
	{ slug: 'brazil', name: 'Brazil', kind: 'country', cohort: 1000, minFollowers: 371, scale: 0.95, flag: '🇧🇷' },
	{ slug: 'france', name: 'France', kind: 'country', cohort: 1000, minFollowers: 344, scale: 0.95, flag: '🇫🇷' },
	{ slug: 'australia', name: 'Australia', kind: 'country', cohort: 1000, minFollowers: 188, scale: 0.9, flag: '🇦🇺' },
	{ slug: 'toronto', name: 'Toronto', kind: 'city', parent: 'Canada', cohort: 1000, minFollowers: 61, scale: 0.85, flag: '🇨🇦' },
	{ slug: 'vancouver', name: 'Vancouver', kind: 'city', parent: 'Canada', cohort: 1000, minFollowers: 44, scale: 0.85, flag: '🇨🇦' },
	{ slug: 'montreal', name: 'Montréal', kind: 'city', parent: 'Canada', cohort: 812, minFollowers: 31, scale: 0.8, flag: '🇨🇦' },
	{ slug: 'ontario', name: 'Ontario', kind: 'region', parent: 'Canada', cohort: 1000, minFollowers: 92, scale: 0.9, flag: '🇨🇦', seed: true },
	{ slug: 'berlin', name: 'Berlin', kind: 'city', parent: 'Germany', cohort: 1000, minFollowers: 120, scale: 0.9, flag: '🇩🇪' },
	{ slug: 'tokyo', name: 'Tokyo', kind: 'city', parent: 'Japan', cohort: 1000, minFollowers: 168, scale: 0.95, flag: '🇯🇵' }
];

const FIRST = ['Ava','Noah','Maya','Leo','Iris','Ezra','Nora','Kai','Zoe','Theo','Lena','Owen','Mila','Arjun','Priya','Hana','Yuki','Sora','Mateo','Lucía','Felix','Clara','Jonas','Elif','Omar','Amara','Ines','Rafael','Sasha','Wren','Jun','Mei','Dev','Anika','Tomás','Freya','Luca','Elio','Nia','Isaac','Ada','Rune','Siddharth','Aiko','Bastien','Chloé','Diego','Emil','Farah','Gus','Hugo','Ivy','Jasper','Kenji','Lior','Marta','Niko','Olu','Pia','Quinn','Rhea','Sven','Tara','Uma','Vik','Willa','Xavi','Yara','Zane'];
const LAST = ['Okafor','Lindqvist','Tanaka','Moreau','Kovač','Haddad','Fischer','Nakamura','Silva','Patel','Reyes','Andersen','Volkov','Chen','Duarte','Sato','Nguyen','Kowalski','Brandt','Ito','Laurent','Mensah','Ortiz','Petrov','Quinn','Rossi','Schmidt','Takahashi','Ueda','Varga','Weiss','Yamada','Zielinski','Abe','Barros','Costa','Dubois','Eriksen','Ferreira','Gallo','Hoffmann','Ibrahim','Jansen','Kim','Lopez','Mori','Novak','Olsen','Park','Rao','Singh','Tran','Ward'];
const HANDLE_TAILS = ['', '', '', 'dev', 'codes', 'hq', 'io', 'labs', 'rs', 'js', '0', 'x', 'build'];
const LANGS = ['TypeScript','Rust','Go','Python','Swift','Kotlin','C++','Ruby','Zig','Elixir','Java','C','Haskell','Lua','Dart','OCaml','C#','PHP'];
const LANG_WEIGHT = [18,9,10,16,5,5,6,4,2,2,6,4,1,2,3,1,4,3];
const REPO_WORDS = ['flux','quill','ember','atlas','orbit','tide','prism','loom','vapor','helix','pylon','grove','cinder','relay','lumen','arbor','drift','kiln','nimbus','shard','trellis','vertex','sable','marrow','fable','glint','harbor','cobalt','fern','ridge'];
const COMPANIES = ['', '', '', '', '@vercel', '@shopify', '@stripe', '@cloudflare', '@github', '@google', '@microsoft', '@mozilla', '@datadog', '@fly-apps', '@supabase', '@linear', 'Freelance', 'Independent', '@1password', '@wealthsimple'];

function weightedLang() {
	const total = LANG_WEIGHT.reduce((a, b) => a + b, 0);
	let r = rand() * total;
	for (let i = 0; i < LANGS.length; i++) if ((r -= LANG_WEIGHT[i]) < 0) return LANGS[i];
	return LANGS[0];
}

// 53 weeks x 7 days ending today, like GitHub's calendar
const DAYS = 371;
function calendar(total, opts) {
	const { weekendRatio, burstiness, offWeeks, trend, idle } = opts;
	const raw = [];
	for (let d = 0; d < DAYS; d++) {
		const dow = d % 7;
		const week = Math.floor(d / 7);
		let w = dow === 0 || dow === 6 ? weekendRatio : 1;
		w *= Math.exp(gauss() * burstiness);
		w *= 1 + trend * (week / 52 - 0.5);
		if (offWeeks.has(week)) w *= 0.03;
		if (rand() < idle) w = 0;
		raw.push(Math.max(0, w));
	}
	const sum = raw.reduce((a, b) => a + b, 0) || 1;
	const counts = raw.map((w) => Math.round((w / sum) * total));
	return counts;
}
function levels(counts) {
	const nz = counts.filter((c) => c > 0).sort((a, b) => a - b);
	if (!nz.length) return '0'.repeat(counts.length);
	const q = (p) => nz[Math.min(nz.length - 1, Math.floor(p * nz.length))];
	const [a, b, c] = [q(0.25), q(0.5), q(0.75)];
	return counts.map((n) => (n === 0 ? 0 : n <= a ? 1 : n <= b ? 2 : n <= c ? 3 : 4)).join('');
}
function weekly(counts) {
	const w = [];
	for (let i = 0; i < counts.length; i += 7) w.push(counts.slice(i, i + 7).reduce((a, b) => a + b, 0));
	return w;
}
function streak(counts) {
	let best = 0, cur = 0;
	for (const c of counts) {
		cur = c > 0 ? cur + 1 : 0;
		best = Math.max(best, cur);
	}
	return best;
}

function makeUser(loc, i, used) {
	let login, name;
	do {
		const f = pick(FIRST), l = pick(LAST);
		name = `${f} ${l}`;
		const style = rand();
		login = (style < 0.4 ? f + l : style < 0.7 ? f[0] + l : f + pick(HANDLE_TAILS))
			.normalize('NFD').replace(/[^\w]/g, '').toLowerCase();
	} while (used.has(login));
	used.add(login);

	const archetype = rand();
	const farm = archetype < 0.035; // the accounts the upstream caps were aimed at
	const maintainer = !farm && archetype > 0.9;
	const s = loc.scale;

	let commits = Math.round(lognormal(1400 * s, 0.95));
	if (rand() < 0.12) commits = Math.round(commits * (3 + rand() * 6)); // genuinely prolific (and AI-assisted) builders
	if (farm) commits = Math.round(18000 + rand() * 70000);
	commits = clamp(commits, 40, farm ? 120000 : 52000);

	const prs = farm ? Math.round(rand() * 8) : Math.round(commits * clamp(lognormal(0.09, 0.7), 0.005, 0.6));
	const merged = farm ? Math.round(prs * 0.5) : Math.round(prs * clamp(0.55 + gauss() * 0.15 + (maintainer ? 0.2 : 0), 0.15, 0.98));
	const reviews = farm ? 0 : Math.round(lognormal(maintainer ? 900 : 110, 1.1));
	const issues = farm ? 0 : Math.round(lognormal(maintainer ? 260 : 40, 1.0));
	const priv = Math.round(lognormal(900 * s, 1.3));
	const repos = farm ? 1 + Math.floor(rand() * 2) : clamp(Math.round(lognormal(maintainer ? 70 : 22, 0.8)), 2, 600);
	const reach = farm ? Math.floor(rand() * 4) : Math.round(lognormal(maintainer ? 60000 : 2800, 1.6));
	const stars = farm ? Math.floor(rand() * 3) : Math.round(lognormal(maintainer ? 9000 : 420, 1.5));
	const followers = Math.round(loc.minFollowers * (1 + Math.abs(lognormal(1.2, 1.4))) + (maintainer ? 3000 : 0));

	const primary = weightedLang();
	const langs = [primary, ...new Set([weightedLang(), weightedLang()])].filter((v, k, a) => a.indexOf(v) === k).slice(0, 3);

	const nTop = farm ? 1 : clamp(Math.round(2 + rand() * 4), 2, 6);
	const shares = Array.from({ length: nTop }, () => rand() ** 2);
	if (farm) shares[0] = 1;
	const shareSum = shares.reduce((a, b) => a + b, 0);
	const ownOrgs = [login, login, pick(['acme-oss', 'opencollective', 'nodejs', 'rust-lang', 'golang', 'pallets', 'denoland', 'tauri-apps', 'withastro', 'sveltejs', 'bevyengine', 'ziglang'])];
	const topRepos = shares
		.map((sh, k) => ({
			name: farm ? `${login}/${pick(['daily-commits', 'green-graph', 'streak', 'auto-log'])}` : `${k === 2 || rand() < 0.3 ? ownOrgs[2] : login}/${pick(REPO_WORDS)}${rand() < 0.3 ? '-' + pick(REPO_WORDS) : ''}`,
			stars: farm ? 0 : Math.round(lognormal(k === 0 ? stars / 3 + 20 : reach / (k + 3), 1.0)),
			commits: Math.round((sh / shareSum) * commits * (farm ? 1 : 0.8)),
			lang: k === 0 ? primary : pick(langs)
		}))
		.sort((a, b) => b.commits - a.commits);
	const focus = topRepos[0].commits / Math.max(1, commits);

	const total = commits + prs + reviews + issues + priv;
	const offWeeks = new Set(Array.from({ length: Math.floor(rand() * 4) }, () => Math.floor(rand() * 53)));
	const counts = calendar(total, {
		weekendRatio: farm ? 1 : clamp(0.15 + rand() * 0.8, 0.05, 1),
		burstiness: farm ? 0.05 : 0.6 + rand() * 0.7,
		offWeeks: farm ? new Set() : offWeeks,
		trend: farm ? 0 : gauss() * 0.8,
		idle: farm ? 0.01 : 0.05 + rand() * 0.45
	});

	return {
		login,
		name,
		avatar: null,
		company: pick(COMPANIES),
		followers,
		langs,
		commits,
		prs,
		merged,
		reviews,
		issues,
		private: priv,
		repos,
		reach,
		stars,
		activeDays: counts.filter((c) => c > 0).length,
		streak: streak(counts),
		focus: Math.round(focus * 1000) / 1000,
		topRepos,
		weeks: weekly(counts),
		days: levels(counts)
	};
}

function seededBraedon() {
	const d = JSON.parse(readFileSync(join(here, 'seed', 'braedon.json'), 'utf8')).data.user;
	const merged = Number(readFileSync(join(here, 'seed', 'braedon-merged.txt'), 'utf8').trim());
	const c = d.contributionsCollection;
	const counts = c.contributionCalendar.weeks.flatMap((w) => w.contributionDays.map((x) => x.contributionCount));
	const padded = [...Array(Math.max(0, DAYS - counts.length)).fill(0), ...counts].slice(-DAYS);
	const topRepos = c.commitContributionsByRepository.map((r) => ({
		name: r.repository.nameWithOwner,
		stars: r.repository.stargazerCount,
		commits: r.contributions.totalCount,
		lang: r.repository.primaryLanguage?.name ?? 'Other'
	}));
	const langs = [...new Set(topRepos.map((r) => r.lang))].slice(0, 3);
	return {
		login: d.login,
		name: d.name,
		avatar: d.avatarUrl,
		company: d.company || '',
		followers: d.followers.totalCount,
		langs,
		commits: c.totalCommitContributions,
		prs: c.totalPullRequestContributions,
		merged,
		reviews: c.totalPullRequestReviewContributions,
		issues: c.totalIssueContributions,
		private: c.restrictedContributionsCount,
		repos: c.totalRepositoriesWithContributedCommits,
		reach: topRepos.reduce((a, r) => a + r.stars, 0) + 1100,
		stars: d.repositories.nodes.reduce((a, r) => a + r.stargazerCount, 0),
		activeDays: padded.filter((x) => x > 0).length,
		streak: streak(padded),
		focus: Math.round((topRepos[0].commits / c.totalCommitContributions) * 1000) / 1000,
		topRepos: topRepos.slice(0, 6),
		weeks: weekly(padded),
		days: levels(padded),
		real: true
	};
}

const index = [];
const people = new Map(); // login -> { user, placements }
const generated = new Date().toISOString();
const RANKED = ['commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars', 'followers'];
const W = { commits: 22, merged: 20, reviews: 12, reach: 18, repos: 10, activeDays: 12, stars: 6 };
const totalW = Object.values(W).reduce((a, b) => a + b, 0);
mkdirSync(join(out, 'u'), { recursive: true });
mkdirSync(join(out, 'days'), { recursive: true });
for (const loc of LOCATIONS) {
	rand = mulberry32(hash(loc.slug));
	const used = new Set();
	const users = Array.from({ length: 180 }, (_, i) => makeUser(loc, i, used));
	if (loc.seed) users.push(seededBraedon());

	// balanced score, same maths as the site (percentile per metric, weighted)
	const score = new Map(users.map((u) => [u.login, 0]));
	for (const [k, w] of Object.entries(W)) {
		const sorted = [...users].sort((a, b) => a[k] - b[k]);
		sorted.forEach((u, i) => score.set(u.login, score.get(u.login) + (100 * w * i) / (sorted.length - 1) / totalW));
	}
	const ranks = new Map(users.map((u) => [u.login, {}]));
	for (const k of [...RANKED, 'score']) {
		const val = (u) => (k === 'score' ? score.get(u.login) : u[k]);
		[...users].sort((a, b) => val(b) - val(a)).forEach((u, i) => (ranks.get(u.login)[k] = i + 1));
	}

	const days = Object.fromEntries(users.map((u) => [u.login, u.days]));
	const file = {
		slug: loc.slug,
		name: loc.name,
		kind: loc.kind,
		parent: loc.parent ?? null,
		flag: loc.flag,
		generated,
		cohort: loc.cohort,
		minFollowers: loc.minFollowers,
		preview: true,
		users: users.map(({ days, ...u }) => u)
	};
	writeFileSync(join(out, `${loc.slug}.json`), JSON.stringify(file));
	writeFileSync(join(out, 'days', `${loc.slug}.json`), JSON.stringify(days));

	for (const u of users) {
		const key = u.login.toLowerCase();
		if (!people.has(key)) people.set(key, { user: u, placements: [] });
		const rec = people.get(key);
		if (rec.user.real !== u.real) continue; // mock logins can collide across locations; only merge the same person
		rec.placements.push({ slug: loc.slug, name: loc.name, flag: loc.flag, kind: loc.kind, of: users.length, score: Math.round(score.get(u.login) * 10) / 10, ranks: ranks.get(u.login) });
	}

	const leader = [...users].sort((a, b) => score.get(b.login) - score.get(a.login))[0];
	index.push({
		slug: loc.slug,
		name: loc.name,
		kind: loc.kind,
		parent: loc.parent ?? null,
		flag: loc.flag,
		cohort: loc.cohort,
		minFollowers: loc.minFollowers,
		commits: users.reduce((a, u) => a + u.commits, 0),
		merged: users.reduce((a, u) => a + u.merged, 0),
		leader: { login: leader.login, name: leader.name, avatar: leader.avatar, weeks: leader.weeks }
	});
}
const shards = new Map();
for (const [key, rec] of people) {
	rec.placements.sort((a, b) => a.ranks.score - b.ranks.score);
	const shard = key.slice(0, 2).padEnd(2, '_');
	if (!shards.has(shard)) shards.set(shard, {});
	shards.get(shard)[key] = { generated, preview: true, ...rec };
}
for (const [shard, profiles] of shards) writeFileSync(join(out, 'u', `${shard}.json`), JSON.stringify(profiles));
writeFileSync(join(out, 'u', 'index.json'), JSON.stringify([...people.keys()]));
writeFileSync(join(out, 'locations.json'), JSON.stringify({ generated, preview: true, locations: index }));
console.log(`wrote ${index.length} locations and ${people.size} profiles to ${out}`);
