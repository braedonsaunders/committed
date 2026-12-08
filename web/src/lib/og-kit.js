// Building blocks for the 1200x630 share cards. Plain JS so both the build script (scripts/og.mjs)
// and the on-demand profile card endpoint can use it. Nodes are satori's React-like element objects.

export const INK = '#0d0f14', MUTED = '#5b606d', DIM = '#959aa6', ACCENT = '#10b981', BG = '#fafaf8';
export const MEDAL = ['#d49a0a', '#8c9bb0', '#c2723f'];

/** @param {string} type @param {Record<string, unknown>} style @param {...unknown} children */
export const h = (type, style, ...children) => ({ type, props: { style: { display: 'flex', ...style }, children: children.flat().filter((c) => c !== null && c !== undefined && c !== false) } });

/** @param {number} n */
export const fmt = (n) => (n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1e5 ? Math.round(n / 1e3) + 'k' : Math.round(n).toLocaleString('en-US'));

/** @param {number} seed */
export function rng(seed) {
	let a = seed;
	return () => {
		a = (a + 0x6d2b79f5) | 0;
		let t = Math.imul(a ^ (a >>> 15), 1 | a);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}
/** @param {string} s */
export const seedOf = (s) => [...s].reduce((a, c) => Math.imul(a ^ c.charCodeAt(0), 16777619), 2166136261) >>> 0;

/** A contribution-graph field that fades out towards the bottom-left, like the site's hero. */
export function field(seed, color = ACCENT) {
	const r = rng(seed);
	const cells = [];
	const cols = 30, rows = 15, step = 42;
	for (let y = 0; y < rows; y++)
		for (let x = 0; x < cols; x++) {
			const fade = Math.max(0, (x / cols) * 1.25 - 0.25) * Math.max(0, 1 - (y / rows) * 0.9);
			const v = (r() * 0.7 + Math.sin(x * 0.35 + y * 0.2) * 0.3) * fade;
			if (v < 0.12) continue;
			const lvl = v > 0.7 ? 0.85 : v > 0.5 ? 0.55 : v > 0.32 ? 0.3 : 0.14;
			cells.push(h('div', { position: 'absolute', left: x * step, top: y * step - 8, width: 32, height: 32, borderRadius: 8, background: color, opacity: lvl }));
		}
	return h('div', { position: 'absolute', top: 0, left: 0, width: '100%', height: '100%' }, cells);
}

export function brand() {
	const ops = [0.25, 0.5, 1, 0.5, 1, 0.7, 1, 0.7, 0.35];
	return h(
		'div',
		{ alignItems: 'center', gap: 14 },
		h('div', { flexWrap: 'wrap', width: 40, gap: 4 }, ops.map((o) => h('div', { width: 10, height: 10, borderRadius: 3, background: ACCENT, opacity: o }))),
		h('div', { fontSize: 30, fontWeight: 600, color: INK, letterSpacing: -0.6 }, 'committed')
	);
}

/** @param {string} n */
const initials = (n) => n.split(/\s+/).map((p) => p[0]).join('').slice(0, 2).toUpperCase();

/** GitHub avatar as an inline image, or a generated gradient disc when it can't be fetched. */
export async function avatar(u, size, ring = 'white', border = 3) {
	if (u.avatar) {
		try {
			const res = await fetch(u.avatar + (u.avatar.includes('?') ? '&' : '?') + `s=${size > 128 ? 256 : 128}`, { signal: AbortSignal.timeout(4000) });
			if (res.ok) {
				const b64 = Buffer.from(await res.arrayBuffer()).toString('base64');
				return { type: 'img', props: { src: `data:${res.headers.get('content-type') || 'image/png'};base64,${b64}`, width: size, height: size, style: { borderRadius: size, border: `${border}px solid ${ring}` } } };
			}
		} catch {}
	}
	const hue = seedOf(u.login) % 360;
	return h('div', { width: size, height: size, borderRadius: size, alignItems: 'center', justifyContent: 'center', color: 'white', fontSize: size * 0.36, fontWeight: 600, background: `linear-gradient(135deg, hsl(${hue} 60% 50%), hsl(${(hue + 60) % 360} 60% 32%))`, border: `${border}px solid ${ring}` }, initials(u.name ?? u.login));
}

// ---------- the per-developer card ----------
const RANKED = ['score', 'commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars'];
export const PHRASE = { score: 'overall', commits: 'for commits', merged: 'for merged pull requests', reviews: 'for code reviews', reach: 'for reach', repos: 'for repos contributed to', activeDays: 'for active days', stars: 'for stars earned' };
const SHORT = { score: 'overall', commits: 'commits', merged: 'merged PRs', reviews: 'reviews', reach: 'reach', repos: 'repos', activeDays: 'active days', stars: 'stars' };
const HUE = { score: '#10b981', commits: '#16a34a', merged: '#7c3aed', reviews: '#d97706', reach: '#0284c7', repos: '#db2777', activeDays: '#0d9488', stars: '#ca8a04' };

/** Their proudest placements: best rank first, overall breaks ties, then smaller places. One per metric. Same as the profile page. */
export function bestPlacements(placements, n = 3) {
	return placements
		.flatMap((pl) => RANKED.map((k) => ({ pl, k, r: pl.ranks[k] ?? 9999 })))
		.sort((a, b) => a.r - b.r || (a.k === 'score' ? -1 : 0) || a.pl.of - b.pl.of)
		.filter((x, i, arr) => arr.findIndex((y) => y.k === x.k) === i)
		.slice(0, n);
}

/** @param {{ generated: string, user: any, placements: any[] }} profile */
export async function profileCard(profile) {
	const u = profile.user;
	const best = bestPlacements(profile.placements);
	const top = best[0];
	const rankColor = top && top.r <= 3 ? MEDAL[top.r - 1] : ACCENT;
	const name = u.name ?? u.login;
	const year = new Date(profile.generated).getUTCFullYear();

	// a year of weekly contributions, drawn as bars along the bottom
	const weeks = (u.weeks ?? []).slice(-52);
	const wmax = Math.max(1, ...weeks);
	const bars = h(
		'div',
		{ alignItems: 'flex-end', gap: 3, height: 64 },
		weeks.map((w) => h('div', { width: 6, height: Math.max(3, Math.round((w / wmax) * 64)), borderRadius: 2, background: ACCENT, opacity: 0.25 + 0.75 * (w / wmax) }))
	);

	const stats = [
		[u.commits, 'commits'],
		[u.merged, 'merged PRs'],
		[u.reviews, 'reviews'],
		[u.activeDays, 'active days']
	];

	return h(
		'div',
		{ width: 1200, height: 630, boxSizing: 'border-box', background: BG, position: 'relative', fontFamily: 'Geist', padding: '56px 64px', flexDirection: 'column', justifyContent: 'space-between' },
		field(seedOf(u.login)),
		h('div', { position: 'absolute', top: 0, left: 0, width: '100%', height: '100%', background: 'linear-gradient(90deg, rgba(250,250,248,1) 45%, rgba(250,250,248,0.6) 75%, rgba(250,250,248,0.15))' }),

		// brand, and where they're ranked
		h(
			'div',
			{ position: 'relative', width: '100%', justifyContent: 'space-between', alignItems: 'center' },
			brand(),
			top ? h('div', { fontSize: 20, color: MUTED, padding: '8px 18px', borderRadius: 40, border: '2px solid rgba(15,20,30,0.08)', background: 'white' }, `${top.pl.flag} ${top.pl.name} · ${year}`) : null
		),

		// who
		h(
			'div',
			{ position: 'relative', alignItems: 'center', gap: 28 },
			await avatar(u, 132, rankColor, 5),
			h(
				'div',
				{ flexDirection: 'column' },
				h('div', { fontSize: name.length > 22 ? 56 : 68, fontWeight: 700, color: INK, letterSpacing: -2.5, lineHeight: 1.05 }, name),
				h('div', { fontSize: 26, color: DIM, marginTop: 6 }, `@${u.login}`)
			)
		),

		// the headline rank
		top
			? h(
					'div',
					{ position: 'relative', alignItems: 'center', gap: 26 },
					h('div', { fontSize: 128, fontWeight: 700, color: rankColor, letterSpacing: -6, lineHeight: 1 }, `#${top.r}`),
					h(
						'div',
						{ flexDirection: 'column', gap: 10 },
						h('div', { fontSize: 38, fontWeight: 600, color: INK, letterSpacing: -1 }, `in ${top.pl.name} ${PHRASE[top.k]}`),
						best.length > 1
							? h(
									'div',
									{ gap: 12 },
									best.slice(1).map((b) =>
										h('div', { alignItems: 'center', gap: 8, fontSize: 21, color: MUTED, padding: '6px 14px', borderRadius: 30, background: 'white', border: '2px solid rgba(15,20,30,0.07)' }, h('div', { width: 10, height: 10, borderRadius: 10, background: HUE[b.k] }), `#${b.r} ${SHORT[b.k]}`)
									)
								)
							: null
					)
				)
			: null,

		// the year in numbers
		h(
			'div',
			{ position: 'relative', width: '100%', justifyContent: 'space-between', alignItems: 'flex-end' },
			h(
				'div',
				{ gap: 40 },
				stats.map(([v, k]) => h('div', { flexDirection: 'column' }, h('div', { fontSize: 38, fontWeight: 700, color: INK, letterSpacing: -1 }, fmt(v)), h('div', { fontSize: 19, color: DIM }, k)))
			),
			bars
		)
	);
}

// satori has no emoji font: draw emoji (the place flags) from Twemoji's SVGs
const emojiCache = new Map();
/** Pass as satori's loadAdditionalAsset. @param {string} code @param {string} segment */
export async function loadAdditionalAsset(code, segment) {
	if (code !== 'emoji') return [];
	const id = [...segment].map((c) => c.codePointAt(0).toString(16)).filter((c) => c !== 'fe0f').join('-');
	if (!emojiCache.has(id))
		emojiCache.set(
			id,
			fetch(`https://cdn.jsdelivr.net/gh/jdecked/twemoji@15.1.0/assets/svg/${id}.svg`, { signal: AbortSignal.timeout(4000) })
				.then(async (r) => (r.ok ? `data:image/svg+xml;base64,${Buffer.from(await r.text()).toString('base64')}` : ''))
				.catch(() => '')
		);
	return (await emojiCache.get(id)) || [];
}
