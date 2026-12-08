// Builds static/data/world.json for the globe: countries, a dot grid of land, and the links
// between countries whose developers commit to the same repositories.
// Run after assemble.mjs (it reads locations.json for slugs and flags). Usage: node scripts/world.mjs [rawDir]
import { readFileSync, readdirSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';
import { feature } from 'topojson-client';
import { geoBounds, geoCentroid, geoContains, geoArea } from 'd3-geo';

const here = dirname(fileURLToPath(import.meta.url));
const rawDir = process.argv[2] ?? join(here, '..', '..', 'data', 'raw');
const dataDir = join(here, '..', 'static', 'data');
const world = createRequire(import.meta.url)('world-atlas/countries-110m.json');

const MAX_PAIRS = 700;

// our place names -> Natural Earth names
const NE = {
	'United States': 'United States of America', 'The Bahamas': 'Bahamas', 'Bosnia and Herzegovina': 'Bosnia and Herz.',
	'Czech Republic': 'Czechia', 'Ivory Coast': "Côte d'Ivoire", 'Democratic Republic of the Congo': 'Dem. Rep. Congo',
	'Republic of the Congo': 'Congo', 'Congo Brazzaville': 'Congo', 'North Macedonia': 'Macedonia', 'Dominican Republic': 'Dominican Rep.',
	'Central African Republic': 'Central African Rep.', 'South Sudan': 'S. Sudan', 'Eswatini': 'eSwatini', 'Equatorial Guinea': 'Eq. Guinea'
};
// places too small for the 110m map: [lat, lon]
const POINTS = {
	Malta: [35.9, 14.4], 'Hong Kong': [22.3, 114.2], Macau: [22.2, 113.55], Singapore: [1.35, 103.8], Bahrain: [26.0, 50.55],
	Mauritius: [-20.3, 57.6], Luxembourg: [49.8, 6.1], Andorra: [42.5, 1.5], Monaco: [43.7, 7.4], Liechtenstein: [47.16, 9.55],
	Maldives: [3.2, 73.2], Barbados: [13.2, -59.55], 'San Marino': [43.94, 12.46]
};

const index = JSON.parse(readFileSync(join(dataDir, 'locations.json'), 'utf8'));
const meta = new Map(index.locations.filter((l) => l.kind === 'country').map((l) => [l.slug, l]));

// ---------- people, by country ----------
const countries = [];
const ciByName = new Map();
const seen = new Set();
const repos = new Map(); // name -> { stars, by: Map<ci, commits> }
for (const f of readdirSync(rawDir).filter((f) => f.endsWith('.json')).sort()) {
	const slug = f.replace(/\.json$/, '');
	const m = meta.get(slug);
	if (!m) continue; // cities, regions, the world
	const raw = JSON.parse(readFileSync(join(rawDir, f), 'utf8'));
	const ci = countries.length;
	const c = { slug, name: m.name, flag: m.flag, devs: raw.users.length, commits: 0, merged: 0, reviews: 0, lat: 0, lon: 0, mapped: false };
	countries.push(c);
	ciByName.set(NE[m.name] ?? m.name, ci);
	for (const u of raw.users) {
		c.commits += u.commits;
		c.merged += u.merged;
		c.reviews += u.reviews;
		const login = u.login.toLowerCase();
		if (seen.has(login)) continue; // someone who matches two countries counts once
		seen.add(login);
		for (const r of u.topRepos ?? []) {
			// own repos count too: a link still needs developers from two countries, and search should find everything
			if (!repos.has(r.name)) repos.set(r.name, { stars: r.stars, by: new Map(), devs: new Map() });
			const rec = repos.get(r.name);
			rec.by.set(ci, (rec.by.get(ci) ?? 0) + r.commits);
			rec.devs.set(ci, (rec.devs.get(ci) ?? 0) + 1);
		}
	}
}

// ---------- geometry ----------
const features = feature(world, world.objects.countries).features.filter((f) => f.properties.name !== 'Antarctica');
for (const f of features) {
	const ci = ciByName.get(f.properties.name);
	if (ci === undefined) continue;
	// the centroid of the largest piece, so France sits in France rather than out at sea
	const polys = f.geometry.type === 'MultiPolygon' ? f.geometry.coordinates.map((c) => ({ type: 'Polygon', coordinates: c })) : [f.geometry];
	const main = polys.reduce((a, b) => (geoArea(b) > geoArea(a) ? b : a));
	const [lon, lat] = geoCentroid(main);
	Object.assign(countries[ci], { lat, lon, mapped: true });
}
for (const c of countries)
	if (!c.mapped && POINTS[c.name]) Object.assign(c, { lat: POINTS[c.name][0], lon: POINTS[c.name][1], mapped: true });

// equal-area-ish dot grid: rows every STEP degrees, columns spaced by 1/cos(lat)
const STEP = 1.5;
const boxes = features.map((f) => geoBounds(f));
const dots = [];
for (let lat = -58 + STEP / 2; lat < 84; lat += STEP) {
	const lonStep = STEP / Math.max(0.2, Math.cos((lat * Math.PI) / 180));
	for (let lon = -180 + lonStep / 2; lon < 180; lon += lonStep) {
		for (let i = 0; i < features.length; i++) {
			const [[x0, y0], [x1, y1]] = boxes[i];
			const inBox = lat >= y0 && lat <= y1 && (x0 <= x1 ? lon >= x0 && lon <= x1 : lon >= x0 || lon <= x1);
			if (inBox && geoContains(features[i], [lon, lat])) {
				dots.push(Math.round(lat * 10) / 10, Math.round(lon * 10) / 10, ciByName.get(features[i].properties.name) ?? -1);
				break;
			}
		}
	}
}

// ---------- links: two countries meet in a repo both commit to ----------
const pairs = new Map();
const shared = [...repos].filter(([, r]) => r.by.size >= 2);
for (const [name, r] of shared) {
	const cis = [...r.by.keys()].filter((ci) => countries[ci].mapped).sort((a, b) => a - b);
	for (let i = 0; i < cis.length; i++)
		for (let j = i + 1; j < cis.length; j++) {
			const key = `${cis[i]}-${cis[j]}`;
			const w = Math.min(r.by.get(cis[i]), r.by.get(cis[j]));
			if (!pairs.has(key)) pairs.set(key, { a: cis[i], b: cis[j], w: 0, via: new Map() });
			const p = pairs.get(key);
			p.w += w;
			p.via.set(name, w);
		}
}
const entry = (r) => [...r.by].filter(([ci]) => countries[ci].mapped).sort((a, b) => b[1] - a[1]).map(([ci, w]) => [ci, w, r.devs.get(ci)]);
const repoList = shared
	.map(([name, r]) => ({ name, stars: r.stars, cs: entry(r) }))
	.filter((r) => r.cs.length >= 2)
	.sort((a, b) => b.cs.length - a.cs.length || b.cs.reduce((s, x) => s + x[1], 0) - a.cs.reduce((s, x) => s + x[1], 0));
const repoIdx = new Map(repoList.map((r, i) => [r.name, i]));
const pairList = [...pairs.values()]
	.sort((x, y) => y.w - x.w)
	.slice(0, MAX_PAIRS)
	.map((p) => [p.a, p.b, p.w, [...p.via].sort((x, y) => y[1] - x[1]).slice(0, 4).filter(([n]) => repoIdx.has(n)).map(([n, w]) => [repoIdx.get(n), w])]);
// everything else worth finding, loaded only when someone searches
const searchOnly = [...repos]
	.filter(([name, r]) => !repoIdx.has(name) && r.stars >= 10)
	.map(([name, r]) => [name, r.stars, entry(r)])
	.filter((x) => x[2].length)
	.sort((a, b) => b[1] - a[1]);
const r1 = (n) => Math.round(n * 100) / 100;
writeFileSync(
	join(dataDir, 'world.json'),
	JSON.stringify({
		generated: index.generated,
		totals: { countries: countries.length, links: pairs.size, repos: repoList.length },
		countries: countries.map((c) => ({ ...c, lat: r1(c.lat), lon: r1(c.lon) })),
		dots,
		pairs: pairList,
		repos: repoList.map((r) => ({ name: r.name, stars: r.stars, cs: r.cs }))
	})
);
writeFileSync(join(dataDir, 'world-search.json'), JSON.stringify(searchOnly));
console.log(`world: ${searchOnly.length} search-only repos, ${countries.length} countries, ${dots.length / 3} dots, ${pairs.size} links (${pairList.length} kept), ${repoList.length} shared repos`);
