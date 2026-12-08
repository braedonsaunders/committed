import type { WorldCountry } from '#lib/Globe.svelte';

export type World = {
	generated: string;
	totals: { countries: number; links: number; repos: number };
	countries: WorldCountry[];
	dots: number[];
	pairs: [number, number, number, [number, number][]][];
	repos: { name: string; stars: number; cs: [number, number, number][] }[];
};

export async function load({ fetch }) {
	const world: World = await (await fetch('/data/world.json')).json();
	return { world };
}
