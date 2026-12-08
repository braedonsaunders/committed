<script lang="ts">
	import { onMount } from 'svelte';
	// drawn in the browser only: crawlers don't need it and it keeps the HTML small
	let mounted = $state(false);
	onMount(() => (mounted = true));
	// GitHub-style year calendar from a string of levels 0–4, revealed with a diagonal sweep.
	let { days, cell = 10, gap = 3, weeks: show = 53, animate = true }: { days: string; cell?: number; gap?: number; weeks?: number; animate?: boolean } = $props();
	const cols = $derived.by(() => {
		const start = Math.max(0, days.length - show * 7);
		const out: number[][] = [];
		for (let i = start; i < days.length; i += 7) out.push([...days.slice(i, i + 7)].map(Number));
		return out;
	});
	const step = $derived(cell + gap);
</script>

{#if mounted}
<svg width={cols.length * step - gap} height={7 * step - gap} viewBox="0 0 {cols.length * step - gap} {7 * step - gap}" class:animate aria-hidden="true">
	{#each cols as col, x}
		{#each col as lvl, y}
			<rect x={x * step} y={y * step} width={cell} height={cell} rx={Math.max(1.5, cell / 4)} class="l{lvl}" style="--i:{x + y * 1.5}" />
		{/each}
	{/each}
</svg>
{:else}
<svg width={cols.length * step - gap} height={7 * step - gap} viewBox="0 0 {cols.length * step - gap} {7 * step - gap}" aria-hidden="true"></svg>
{/if}

<style>
	svg {
		display: block;
		max-width: 100%;
		height: auto;
	}
	rect {
		fill: var(--accent);
		transform-box: fill-box;
		transform-origin: center;
	}
	.l0 {
		fill: rgba(15, 20, 30, 0.050);
	}
	.l1 {
		fill-opacity: 0.22;
	}
	.l2 {
		fill-opacity: 0.42;
	}
	.l3 {
		fill-opacity: 0.68;
	}
	.l4 {
		fill-opacity: 1;
	}
	.animate rect {
		opacity: 0;
		animation: pop 500ms var(--spring) calc(var(--i) * 9ms) forwards;
	}
	@keyframes pop {
		from {
			opacity: 0;
			transform: scale(0.2);
		}
		to {
			opacity: 1;
			transform: scale(1);
		}
	}
</style>
