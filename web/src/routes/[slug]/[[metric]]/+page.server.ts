import { readFileSync } from 'node:fs';

// built ahead of time: each place's default (score) leaderboard; metric pages render on demand
export function entries() {
	const idx: { locations: { slug: string }[] } = JSON.parse(readFileSync('static/data/locations.json', 'utf8'));
	return idx.locations.map((l) => ({ slug: l.slug }));
}
