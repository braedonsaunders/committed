import { abs } from '#lib/site';

export const prerender = true;

export function GET() {
	return new Response(`User-agent: *\nAllow: /\nDisallow: /data/days/\n\nSitemap: ${abs('/sitemap.xml')}\n`, { headers: { 'Content-Type': 'text/plain' } });
}
