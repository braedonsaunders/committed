<script lang="ts">
	import { onMount } from 'svelte';
	// drawn in the browser only: crawlers don't need it and it keeps the HTML small
	let mounted = $state(false);
	onMount(() => (mounted = true));
	let { values, width = 120, height = 28, color = 'var(--accent)', fill = true, delay = 0 }: { values: number[]; width?: number; height?: number; color?: string; fill?: boolean; delay?: number } = $props();

	const id = `sp${Math.random().toString(36).slice(2, 8)}`;
	const path = $derived.by(() => {
		const max = Math.max(1, ...values);
		const n = values.length;
		const pts = values.map((v, i) => [(i / (n - 1)) * width, height - 2 - (v / max) * (height - 4)]);
		// catmull-rom → bezier for a soft line
		let d = `M${pts[0][0].toFixed(1)},${pts[0][1].toFixed(1)}`;
		for (let i = 0; i < pts.length - 1; i++) {
			const p0 = pts[i - 1] ?? pts[i], p1 = pts[i], p2 = pts[i + 1], p3 = pts[i + 2] ?? p2;
			const c1 = [p1[0] + (p2[0] - p0[0]) / 6, p1[1] + (p2[1] - p0[1]) / 6];
			const c2 = [p2[0] - (p3[0] - p1[0]) / 6, p2[1] - (p3[1] - p1[1]) / 6];
			d += ` C${c1[0].toFixed(1)},${c1[1].toFixed(1)} ${c2[0].toFixed(1)},${c2[1].toFixed(1)} ${p2[0].toFixed(1)},${p2[1].toFixed(1)}`;
		}
		return d;
	});
</script>

{#if mounted}
<svg viewBox="0 0 {width} {height}" {width} {height} preserveAspectRatio="none" style="--d:{delay}ms; color:{color}" aria-hidden="true">
	<defs>
		<linearGradient id={id} x1="0" x2="0" y1="0" y2="1">
			<stop offset="0" stop-color="currentColor" stop-opacity="0.28" />
			<stop offset="1" stop-color="currentColor" stop-opacity="0" />
		</linearGradient>
	</defs>
	{#if fill}<path class="area" d="{path} L{width},{height} L0,{height} Z" fill="url(#{id})" />{/if}
	<path class="line" d={path} fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" pathLength="1" vector-effect="non-scaling-stroke" />
</svg>
{:else}
<svg width={width} height={height} viewBox="0 0 {width} {height}" aria-hidden="true"></svg>
{/if}

<style>
	svg {
		display: block;
		overflow: visible;
	}
	.line {
		stroke-dasharray: 1;
		stroke-dashoffset: 1;
		animation: draw 1.4s var(--ease) var(--d) forwards;
	}
	.area {
		opacity: 0;
		animation: fade 1.2s var(--ease) calc(var(--d) + 300ms) forwards;
	}
	@keyframes draw {
		to {
			stroke-dashoffset: 0;
		}
	}
	@keyframes fade {
		to {
			opacity: 1;
		}
	}
</style>
