import { error } from '@sveltejs/kit';
import type { MetricKey, User } from '#lib/data';

export type Placement = { slug: string; name: string; flag: string; kind: string; of: number; score: number; ranks: Partial<Record<MetricKey, number>> };
export type Profile = { generated: string; preview: boolean; user: User; placements: Placement[] };

export async function load({ fetch, params }) {
	const res = await fetch(`/data/u/${params.login.toLowerCase()}.json`);
	if (!res.ok) error(404, 'Not ranked anywhere yet');
	const profile: Profile = await res.json();
	return { profile };
}
