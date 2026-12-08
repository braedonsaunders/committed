<script lang="ts">
	import '../app.css';
	import Header from '#lib/Header.svelte';
	import Palette from '#lib/Palette.svelte';
	import { dev } from '$app/environment';
	import { injectAnalytics } from '@vercel/analytics/sveltekit';
	import { injectSpeedInsights } from '@vercel/speed-insights/sveltekit';

	injectAnalytics({ mode: dev ? 'development' : 'production' });
	injectSpeedInsights();

	let { data, children } = $props();
	let open = $state(false);
</script>

<Header onsearch={() => (open = true)} />
<Palette bind:open locations={data.index.locations} />

<main>
	{@render children()}
</main>

<footer class="wrap">
	<div class="left">
		<strong>committed</strong>
		<span>Uncapped rankings. Every metric shown, nobody hidden.</span>
	</div>
	<div class="right">
		<span>Built on <a href="https://github.com/ashkulz/committers.top">committers.top</a> (MIT)</span>
		<a href="/about">How it works</a>
		<a href="https://github.com/braedonsaunders/committed">GitHub</a>
	</div>
</footer>

<style>
	main {
		min-height: 70vh;
	}
	footer {
		display: flex;
		justify-content: space-between;
		gap: 24px;
		flex-wrap: wrap;
		padding: 48px 0 56px;
		margin-top: 96px;
		border-top: 1px solid var(--line);
		color: var(--dim);
		font-size: 13px;
	}
	.left {
		display: flex;
		gap: 12px;
		align-items: baseline;
		flex-wrap: wrap;
	}
	.left strong {
		color: var(--muted);
		font-weight: 600;
	}
	.right {
		display: flex;
		gap: 20px;
		flex-wrap: wrap;
	}
	a {
		color: var(--muted);
		transition: color 200ms;
	}
	a:hover {
		color: var(--text);
	}
</style>
