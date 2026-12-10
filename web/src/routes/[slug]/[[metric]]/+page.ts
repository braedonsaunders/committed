import { error } from '@sveltejs/kit';
import type { Location } from '#lib/data';
import { slugToMetric } from '#lib/data';
import { cdnCache } from '#lib/cache';

export const prerender = 'auto';

export async function load({ fetch, params, setHeaders }) {
	const by = slugToMetric(params.metric);
	if (!by) error(404, 'No such ranking');
	const res = await fetch(`/data/${params.slug}.json`);
	if (!res.ok) error(404, 'No such location');
	const location: Location = await res.json();
	setHeaders(cdnCache); // no effect on prerendered pages or in the browser
	return { location, by };
}
