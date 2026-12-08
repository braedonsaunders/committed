import type { LocationSummary, MetricKey } from '#lib/data';
import { MORE, PRIMARY, locationPath, profilePath } from '#lib/data';
import { abs } from '#lib/site';

export const prerender = true;

export async function GET({ fetch }) {
	const idx: { generated: string; locations: LocationSummary[] } = await (await fetch('/data/locations.json')).json();
	const logins: string[] = await (await fetch('/data/u/index.json')).json();
	const lastmod = idx.generated.slice(0, 10);
	const url = (path: string, priority: number, freq = 'weekly') =>
		`<url><loc>${abs(path)}</loc><lastmod>${lastmod}</lastmod><changefreq>${freq}</changefreq><priority>${priority.toFixed(1)}</priority></url>`;
	const metrics: MetricKey[] = [...PRIMARY, ...MORE];
	const urls = [
		url('/', 1, 'daily'),
		url('/about', 0.4, 'monthly'),
		...idx.locations.flatMap((l) => metrics.map((k) => url(locationPath(l.slug, k), k === 'score' ? (l.kind === 'country' || l.kind === 'world' ? 0.9 : 0.8) : 0.6, 'daily'))),
		...logins.map((login) => url(profilePath(login), 0.5))
	];
	const body = `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join('\n')}\n</urlset>\n`;
	return new Response(body, { headers: { 'Content-Type': 'application/xml' } });
}
