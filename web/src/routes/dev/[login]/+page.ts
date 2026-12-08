import { error } from '@sveltejs/kit';
import type { MetricKey, User } from '#lib/data';
import { shardOf } from '#lib/data';

export type Placement = { slug: string; name: string; flag: string; kind: string; of: number; score: number; ranks: Partial<Record<MetricKey, number>> };
export type Profile = { generated: string; preview: boolean; user: User; placements: Placement[] };

export const prerender = false;
export const config = { isr: { expiration: 6 * 3600, allowQuery: [] } };

export async function load({ fetch, params }) {
	const login = params.login.toLowerCase();
	const res = await fetch(`/data/u/${shardOf(login)}.json`);
	const shard: Record<string, Profile> = res.ok ? await res.json() : {};
	if (!shard[login]) error(404, 'Not ranked anywhere yet');
	return { profile: shard[login] };
}
