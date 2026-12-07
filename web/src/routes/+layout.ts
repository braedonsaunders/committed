import type { LocationSummary } from '#lib/data';

export const prerender = true;
export const trailingSlash = 'never';

export async function load({ fetch }) {
	const res = await fetch('/data/locations.json');
	const index: { generated: string; preview: boolean; locations: LocationSummary[] } = await res.json();
	return { index };
}
