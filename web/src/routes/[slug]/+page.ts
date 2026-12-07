import { error } from '@sveltejs/kit';
import type { Location } from '#lib/data';

// every location is linked from the home page, so the prerender crawler finds them all
export async function load({ fetch, params }) {
	const res = await fetch(`/data/${params.slug}.json`);
	if (!res.ok) error(404, 'No such location');
	const location: Location = await res.json();
	return { location };
}
