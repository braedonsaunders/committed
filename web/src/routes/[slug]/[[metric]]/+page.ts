import { error } from '@sveltejs/kit';
import type { Location } from '#lib/data';
import { slugToMetric } from '#lib/data';

export const prerender = 'auto';
export const config = { isr: { expiration: 6 * 3600, allowQuery: [] } };

export async function load({ fetch, params }) {
	const by = slugToMetric(params.metric);
	if (!by) error(404, 'No such ranking');
	const res = await fetch(`/data/${params.slug}.json`);
	if (!res.ok) error(404, 'No such location');
	const location: Location = await res.json();
	return { location, by };
}
