import { error } from '@sveltejs/kit';
import { shardOf } from '#lib/data';
import { cdnCache } from '#lib/cache';
import type { Profile } from './+page';

export const prerender = false;

// A server load: only this developer's profile goes into the page. A universal
// load inlined the whole shard it fetched (~700 KB, a few hundred profiles).
export async function load({ fetch, params, setHeaders }) {
	const login = params.login.toLowerCase();
	const res = await fetch(`/data/u/${shardOf(login)}.json`);
	const shard: Record<string, Profile> = res.ok ? await res.json() : {};
	if (!shard[login]) error(404, 'Not ranked anywhere yet');
	setHeaders(cdnCache);
	return { profile: shard[login] };
}
