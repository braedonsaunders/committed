import adapter from '@sveltejs/adapter-vercel';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		sveltekit({
			adapter: adapter({ runtime: 'nodejs22.x' }),
			// Only the main pages are built ahead of time (home, about, each place's leaderboard).
			// Per-metric rankings and developer profiles render on first request and are cached (ISR),
			// which keeps deploys small however many places and people there are.
			prerender: { crawl: false, entries: ['*'], handleHttpError: 'warn', handleMissingId: 'ignore' }
		})
	],
	server: { host: true, allowedHosts: true }
});
