import { error } from '@sveltejs/kit';
import { read } from '$app/server';
import satori from 'satori';
import { Resvg, initWasm } from '@resvg/resvg-wasm';
import resvgWasm from '@resvg/resvg-wasm/index_bg.wasm?url';
import geist400 from '@fontsource/geist/files/geist-latin-400-normal.woff?url';
import geist600 from '@fontsource/geist/files/geist-latin-600-normal.woff?url';
import geist700 from '@fontsource/geist/files/geist-latin-700-normal.woff?url';
import { profileCard, loadAdditionalAsset } from '#lib/og-kit.js';
import { shardOf } from '#lib/data';
import { cdnCache } from '#lib/cache';
import type { Profile } from '../+page';

// Each developer's share card, drawn on first request and cached by the CDN like the pages.
export const prerender = false;

let ready: Promise<{ name: string; data: ArrayBuffer; weight: 400 | 600 | 700; style: 'normal' }[]> | undefined;
const setup = () =>
	(ready ??= (async () => {
		await initWasm(read(resvgWasm).arrayBuffer());
		return Promise.all(
			([[400, geist400], [600, geist600], [700, geist700]] as const).map(async ([weight, url]) => ({ name: 'Geist', data: await read(url).arrayBuffer(), weight, style: 'normal' as const }))
		);
	})());

export async function GET({ params, fetch }) {
	const login = params.login.toLowerCase();
	const res = await fetch(`/data/u/${shardOf(login)}.json`);
	const profile: Profile | undefined = res.ok ? (await res.json())[login] : undefined;
	if (!profile) error(404, 'Not ranked anywhere yet');

	const fonts = await setup();
	const svg = await satori(await profileCard(profile), { width: 1200, height: 630, fonts, loadAdditionalAsset });
	const png = new Resvg(svg, { fitTo: { mode: 'width', value: 1200 } }).render().asPng();
	return new Response(png, { headers: { 'content-type': 'image/png', ...cdnCache } });
}
