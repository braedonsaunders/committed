<script lang="ts">
	import { goto } from '$app/navigation';
	import { fade, scale } from 'svelte/transition';
	import { cubicOut } from 'svelte/easing';
	import type { LocationSummary } from './data';
	import { fmt } from './data';

	let { open = $bindable(false), locations }: { open?: boolean; locations: LocationSummary[] } = $props();
	let q = $state('');
	let sel = $state(0);
	let input: HTMLInputElement | undefined = $state();

	const norm = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
	const results = $derived.by(() => {
		const n = norm(q.trim());
		if (!n) return locations;
		return locations
			.map((l) => {
				const name = norm(l.name);
				const i = name.indexOf(n);
				const parent = l.parent ? norm(l.parent) : '';
				const score = i === 0 ? 0 : i > 0 ? 1 : parent.includes(n) ? 2 : -1;
				return { l, score };
			})
			.filter((r) => r.score >= 0)
			.sort((a, b) => a.score - b.score)
			.map((r) => r.l);
	});

	$effect(() => {
		if (open) {
			q = '';
			sel = 0;
			queueMicrotask(() => input?.focus());
		}
	});
	$effect(() => {
		void q;
		sel = 0;
	});

	function go(slug: string) {
		open = false;
		goto(`/${slug}`);
	}
	function key(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') {
			sel = Math.min(results.length - 1, sel + 1);
			e.preventDefault();
		} else if (e.key === 'ArrowUp') {
			sel = Math.max(0, sel - 1);
			e.preventDefault();
		} else if (e.key === 'Enter' && results[sel]) go(results[sel].slug);
		else if (e.key === 'Escape') open = false;
	}
</script>

<svelte:window
	onkeydown={(e) => {
		if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
			e.preventDefault();
			open = !open;
		} else if (e.key === '/' && !open && !(e.target instanceof HTMLInputElement)) {
			e.preventDefault();
			open = true;
		}
	}}
/>

{#if open}
	<div class="back" transition:fade={{ duration: 180 }} onclick={() => (open = false)} role="presentation"></div>
	<div class="pal" role="dialog" aria-label="Search locations" transition:scale={{ start: 0.96, duration: 220, easing: cubicOut }}>
		<div class="field">
			<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
			<input bind:this={input} bind:value={q} onkeydown={key} placeholder="Search a country, region or city…" spellcheck="false" />
			<span class="kbd">esc</span>
		</div>
		<ul>
			{#each results as l, i (l.slug)}
				<li>
					<button class:sel={i === sel} onmouseenter={() => (sel = i)} onclick={() => go(l.slug)}>
						<span class="flag">{l.flag}</span>
						<span class="nm">{l.name}{#if l.parent}<em>{l.parent}</em>{/if}</span>
						<span class="meta num">{fmt(l.commits)} commits</span>
						<span class="arrow">↵</span>
					</button>
				</li>
			{:else}
				<li class="none">No location matches “{q}”.</li>
			{/each}
		</ul>
	</div>
{/if}

<style>
	.back {
		position: fixed;
		inset: 0;
		z-index: 60;
		background: rgba(236, 238, 242, 0.55);
		backdrop-filter: blur(8px);
	}
	.pal {
		position: fixed;
		z-index: 61;
		left: 50%;
		top: 14vh;
		translate: -50% 0;
		width: min(600px, calc(100% - 32px));
		border-radius: 18px;
		background: rgba(255, 255, 255, 0.92);
		border: 1px solid var(--line-2);
		box-shadow: 0 40px 120px -20px rgba(20, 28, 45, 0.16), 0 0 0 1px rgba(15, 20, 30, 0.022), 0 0 80px -30px var(--accent);
		backdrop-filter: blur(24px) saturate(1.4);
		overflow: hidden;
	}
	.field {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 16px 18px;
		border-bottom: 1px solid var(--line);
		color: var(--muted);
	}
	input {
		flex: 1;
		background: none;
		border: 0;
		outline: 0;
		font-size: 17px;
		color: var(--text);
	}
	input::placeholder {
		color: var(--dim);
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 8px;
		max-height: min(420px, 60vh);
		overflow-y: auto;
	}
	li button {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 12px;
		border-radius: 10px;
		text-align: left;
		transition: background 120ms;
	}
	li button.sel {
		background: var(--panel-2);
	}
	.flag {
		font-size: 18px;
	}
	.nm {
		flex: 1;
		font-weight: 500;
	}
	.nm em {
		font-style: normal;
		color: var(--dim);
		font-weight: 400;
		margin-left: 8px;
		font-size: 13px;
	}
	.meta {
		color: var(--dim);
		font-size: 12px;
	}
	.arrow {
		color: var(--dim);
		opacity: 0;
		transition: opacity 120ms;
	}
	.sel .arrow {
		opacity: 1;
	}
	.none {
		padding: 22px;
		color: var(--dim);
		text-align: center;
	}
</style>
