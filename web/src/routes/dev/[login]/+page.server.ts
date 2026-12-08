import { readFileSync } from 'node:fs';

// profile pages are prerendered for everyone in the data, not just people linked from a page
export function entries() {
	const logins: string[] = JSON.parse(readFileSync('static/data/u/index.json', 'utf8'));
	return logins.map((login) => ({ login }));
}
