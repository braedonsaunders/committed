// Builds the social share images (1200x630) and app icons into static/ from the site data.
import { mkdirSync, readFileSync, writeFileSync, existsSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import satori from 'satori';
import { Resvg } from '@resvg/resvg-js';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const dataDir = join(root, 'static', 'data');
const ogDir = join(root, 'static', 'og');
mkdirSync(ogDir, { recursive: true });

const font = (w) => readFileSync(join(root, 'node_modules/@fontsource/geist/files', `geist-latin-${w}-normal.woff`));
const fonts = [400, 600, 700].map((w) => ({ name: 'Geist', data: font(w), weight: w, style: 'normal' }));

const INK = '#0d0f14', MUTED = '#5b606d', DIM = '#959aa6', ACCENT = '#10b981', BG = '#fafaf8';
const h = (type, style, ...children) => ({ type, props: { style: { display: 'flex', ...style }, children: children.flat().filter((c) => c !== null && c !== undefined && c !== false) } });
const fmt = (n) => (n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1e5 ? Math.round(n / 1e3) + 'k' : Math.round(n).toLocaleString('en-US'));

function rng(seed) {
	let a = seed;
	return () => {
		a = (a + 0x6d2b79f5) | 0;
		let t = Math.imul(a ^ (a >>> 15), 1 | a);
		t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
		return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
	};
}
const seedOf = (s) => [...s].reduce((a, c) => Math.imul(a ^ c.charCodeAt(0), 16777619), 2166136261) >>> 0;

// a contribution-graph field that fades out towards the bottom-left, like the site's hero
function field(seed) {
	const r = rng(seed);
	const cells = [];
	const cols = 30, rows = 15, step = 42;
	for (let y = 0; y < rows; y++)
		for (let x = 0; x < cols; x++) {
			const fade = Math.max(0, (x / cols) * 1.25 - 0.25) * Math.max(0, 1 - (y / rows) * 0.9);
			const v = (r() * 0.7 + Math.sin(x * 0.35 + y * 0.2) * 0.3) * fade;
			if (v < 0.12) continue;
			const lvl = v > 0.7 ? 0.85 : v > 0.5 ? 0.55 : v > 0.32 ? 0.3 : 0.14;
			cells.push(h('div', { position: 'absolute', left: x * step, top: y * step - 8, width: 32, height: 32, borderRadius: 8, background: ACCENT, opacity: lvl }));
		}
	return h('div', { position: 'absolute', top: 0, left: 0, width: '100%', height: '100%' }, cells);
}

function brand() {
	const ops = [0.25, 0.5, 1, 0.5, 1, 0.7, 1, 0.7, 0.35];
	return h(
		'div',
		{ alignItems: 'center', gap: 14 },
		h('div', { flexWrap: 'wrap', width: 40, gap: 4 }, ops.map((o) => h('div', { width: 10, height: 10, borderRadius: 3, background: ACCENT, opacity: o }))),
		h('div', { fontSize: 30, fontWeight: 600, color: INK, letterSpacing: -0.6 }, 'committed')
	);
}

const initials = (n) => n.split(/\s+/).map((p) => p[0]).join('').slice(0, 2).toUpperCase();
async function avatar(u, size) {
	if (u.avatar) {
		try {
			const res = await fetch(u.avatar + (u.avatar.includes('?') ? '&' : '?') + 's=128', { signal: AbortSignal.timeout(4000) });
			if (res.ok) {
				const b64 = Buffer.from(await res.arrayBuffer()).toString('base64');
				return { type: 'img', props: { src: `data:${res.headers.get('content-type') || 'image/png'};base64,${b64}`, width: size, height: size, style: { borderRadius: size, border: '3px solid white' } } };
			}
		} catch {}
	}
	const hue = seedOf(u.login) % 360;
	return h('div', { width: size, height: size, borderRadius: size, alignItems: 'center', justifyContent: 'center', color: 'white', fontSize: size * 0.36, fontWeight: 600, background: `linear-gradient(135deg, hsl(${hue} 60% 50%), hsl(${(hue + 60) % 360} 60% 32%))`, border: '3px solid white' }, initials(u.name ?? u.login));
}

async function render(node, file, w = 1200, hgt = 630) {
	const svg = await satori(node, { width: w, height: hgt, fonts });
	writeFileSync(file, new Resvg(svg, { fitTo: { mode: 'width', value: w } }).render().asPng());
}

function balanced(users) {
	const W = { commits: 22, merged: 20, reviews: 12, reach: 18, repos: 10, activeDays: 12, stars: 6 };
	const s = new Map(users.map((u) => [u.login, 0]));
	for (const [k, w] of Object.entries(W)) [...users].sort((a, b) => a[k] - b[k]).forEach((u, i) => s.set(u.login, s.get(u.login) + (w * i) / Math.max(1, users.length - 1)));
	return [...users].sort((a, b) => s.get(b.login) - s.get(a.login));
}

async function locationCard(loc) {
	const top = balanced(loc.users).slice(0, 3);
	const sum = (k) => loc.users.reduce((a, u) => a + u[k], 0);
	const medal = ['#d49a0a', '#8c9bb0', '#c2723f'];
	const pre = loc.name === 'Worldwide' ? 'Top GitHub developers' : 'Top GitHub developers in';
	const rows = await Promise.all(
		top.map(async (u, i) =>
			h(
				'div',
				{ alignItems: 'center', gap: 18 },
				h('div', { width: 34, fontSize: 26, fontWeight: 700, color: medal[i] }, `${i + 1}`),
				await avatar(u, 48),
				h('div', { flexDirection: 'column' }, h('div', { fontSize: 25, fontWeight: 600, color: INK }, u.name ?? u.login), h('div', { fontSize: 18, color: DIM }, `${fmt(u.commits)} commits · ${fmt(u.merged)} merged PRs`))
			)
		)
	);
	return h(
		'div',
		{ width: 1200, height: 630, boxSizing: 'border-box', background: BG, position: 'relative', fontFamily: 'Geist', padding: 64, flexDirection: 'column', justifyContent: 'space-between' },
		field(seedOf(loc.slug)),
		h('div', { position: 'absolute', top: 0, left: 0, width: '100%', height: '100%', background: 'linear-gradient(90deg, rgba(250,250,248,1) 40%, rgba(250,250,248,0.55) 75%, rgba(250,250,248,0.1))' }),
		h('div', { position: 'relative', width: '100%', justifyContent: 'space-between', alignItems: 'center' }, brand(), h('div', { fontSize: 20, color: MUTED, padding: '8px 18px', borderRadius: 40, border: '2px solid rgba(15,20,30,0.08)', background: 'white' }, 'Uncapped · nobody hidden')),
		h(
			'div',
			{ position: 'relative', flexDirection: 'column' },
			h('div', { fontSize: 30, color: MUTED, fontWeight: 600 }, pre),
			h('div', { fontSize: loc.name.length > 14 ? 96 : 120, fontWeight: 700, color: INK, letterSpacing: -5, lineHeight: 1 }, loc.name)
		),
		h(
			'div',
			{ position: 'relative', width: '100%', justifyContent: 'space-between', alignItems: 'flex-end' },
			h('div', { flexDirection: 'column', gap: 12 }, rows),
			h(
				'div',
				{ flexDirection: 'column', alignItems: 'flex-end', gap: 6 },
				...[
					['commits', sum('commits')],
					['merged PRs', sum('merged')],
					['reviews', sum('reviews')]
				].map(([k, v]) => h('div', { alignItems: 'baseline', gap: 10 }, h('div', { fontSize: 34, fontWeight: 700, color: INK }, fmt(v)), h('div', { fontSize: 20, color: DIM }, k)))
			)
		)
	);
}

function homeCard(index) {
	const total = index.locations.reduce((a, l) => a + l.commits, 0);
	return h(
		'div',
		{ width: 1200, height: 630, boxSizing: 'border-box', background: BG, position: 'relative', fontFamily: 'Geist', padding: 64, flexDirection: 'column', justifyContent: 'space-between' },
		field(7),
		h('div', { position: 'absolute', top: 0, left: 0, width: '100%', height: '100%', background: 'linear-gradient(90deg, rgba(250,250,248,1) 35%, rgba(250,250,248,0.4) 80%, rgba(250,250,248,0.1))' }),
		h('div', { position: 'relative' }, brand()),
		h(
			'div',
			{ position: 'relative', flexDirection: 'column' },
			h('div', { fontSize: 128, fontWeight: 700, color: INK, letterSpacing: -6, lineHeight: 1 }, 'Every commit'),
			h('div', { fontSize: 128, fontWeight: 700, color: ACCENT, letterSpacing: -6, lineHeight: 1 }, 'counts.')
		),
		h(
			'div',
			{ position: 'relative', fontSize: 28, color: MUTED, gap: 28 },
			h('div', {}, `${index.locations.length} places`),
			h('div', {}, `${fmt(total)} commits ranked`),
			h('div', {}, 'merged PRs · reviews · reach'),
			h('div', { color: ACCENT, fontWeight: 600 }, 'no caps')
		)
	);
}

function icon(size) {
	const ops = [0.25, 0.5, 1, 0.5, 1, 0.7, 1, 0.7, 0.35];
	const cell = size * 0.2, gap = size * 0.06;
	return h('div', { width: '100%', height: '100%', background: 'white', alignItems: 'center', justifyContent: 'center' }, h('div', { flexWrap: 'wrap', width: cell * 3 + gap * 2, gap }, ops.map((o) => h('div', { width: cell, height: cell, borderRadius: cell * 0.28, background: ACCENT, opacity: o }))));
}

const index = JSON.parse(readFileSync(join(dataDir, 'locations.json'), 'utf8'));
const t0 = Date.now();
await render(homeCard(index), join(ogDir, 'home.png'));
for (const l of index.locations) {
	const loc = JSON.parse(readFileSync(join(dataDir, `${l.slug}.json`), 'utf8'));
	await render(await locationCard(loc), join(ogDir, `${l.slug}.png`));
}
await render(icon(512), join(root, 'static', 'icon-512.png'), 512, 512);
await render(icon(180), join(root, 'static', 'apple-touch-icon.png'), 180, 180);
console.log(`og: ${index.locations.length + 1} cards + icons in ${((Date.now() - t0) / 1000).toFixed(1)}s`);
