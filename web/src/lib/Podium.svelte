<script lang="ts">
	import { flip } from 'svelte/animate';
	import { quintOut } from 'svelte/easing';
	import Avatar from './Avatar.svelte';
	import Counter from './Counter.svelte';
	import Sparkline from './Sparkline.svelte';
	import type { MetricKey, Ranked } from './data';
	import { metric } from './data';

	let { top, by, onpick }: { top: Ranked[]; by: MetricKey; onpick: (login: string) => void } = $props();
	const METAL = ['var(--gold)', 'var(--silver)', 'var(--bronze)'];
	const m = $derived(metric(by));

	function spot(e: PointerEvent) {
		const el = e.currentTarget as HTMLElement;
		const r = el.getBoundingClientRect();
		el.style.setProperty('--mx', `${e.clientX - r.left}px`);
		el.style.setProperty('--my', `${e.clientY - r.top}px`);
	}
</script>

<div class="podium">
	{#each top as u, i (u.login)}
		<button class="card" style="--metal:{METAL[i]}; --d:{i * 80}ms" animate:flip={{ duration: 700, easing: quintOut }} onpointermove={spot} onclick={() => onpick(u.login)}>
			<span class="place num">{i + 1}</span>
			<Avatar login={u.login} name={u.name} src={u.avatar} size={46} ring={METAL[i]} />
			<span class="id">
				<strong>{u.name ?? u.login}</strong>
				<span>@{u.login}</span>
			</span>
			<span class="val">
				<span class="big"><Counter value={u[by] as number} key={by} /></span>
				<span class="unit">{m.unit}</span>
			</span>
			<span class="spark"><Sparkline values={u.weeks} width={300} height={22} color={METAL[i]} delay={250 + i * 100} /></span>
		</button>
	{/each}
</div>

<style>
	.podium {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 12px;
	}
	.card {
		position: relative;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		grid-template-rows: auto auto;
		align-items: center;
		column-gap: 12px;
		row-gap: 10px;
		padding: 14px 16px 12px 14px;
		border-radius: 18px;
		text-align: left;
		background:
			radial-gradient(260px circle at var(--mx, -200px) var(--my, -200px), color-mix(in oklab, var(--metal) 14%, transparent), transparent 70%),
			linear-gradient(180deg, var(--surface), color-mix(in oklab, var(--surface) 92%, var(--metal)));
		border: 1px solid var(--line);
		box-shadow: 0 1px 2px rgba(20, 28, 45, 0.04), 0 10px 30px -18px rgba(20, 28, 45, 0.18);
		overflow: hidden;
		transition: transform 400ms var(--ease), border-color 300ms, box-shadow 400ms;
		animation: rise 800ms var(--ease) var(--d) both;
	}
	.card:hover {
		transform: translateY(-2px);
		border-color: color-mix(in oklab, var(--metal) 45%, var(--line));
		box-shadow: 0 1px 2px rgba(20, 28, 45, 0.04), 0 18px 40px -20px color-mix(in oklab, var(--metal) 70%, transparent);
	}
	.card::before {
		content: '';
		position: absolute;
		inset: 0 0 auto;
		height: 2px;
		background: linear-gradient(90deg, transparent, var(--metal), transparent);
	}
	.place {
		position: absolute;
		top: 8px;
		left: 12px;
		z-index: 2;
		width: 18px;
		height: 18px;
		display: grid;
		place-items: center;
		border-radius: 50%;
		font-size: 10.5px;
		font-weight: 700;
		color: white;
		background: var(--metal);
		box-shadow: 0 2px 8px -2px var(--metal);
	}
	.id {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.id strong {
		font-size: 14.5px;
		font-weight: 600;
		letter-spacing: -0.01em;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.id span {
		color: var(--muted);
		font-size: 12.5px;
	}
	.val {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
	}
	.big {
		font-size: 26px;
		font-weight: 650;
		letter-spacing: -0.04em;
		line-height: 1.05;
	}
	.unit {
		color: var(--dim);
		font-size: 11px;
	}
	.spark {
		grid-column: 1 / -1;
	}
	.spark :global(svg) {
		width: 100%;
		height: 22px;
	}
	@keyframes rise {
		from {
			opacity: 0;
			translate: 0 14px;
			filter: blur(4px);
		}
	}
	/* narrow screens: three compact medal cards side by side */
	@media (max-width: 820px) {
		.podium {
			gap: 8px;
		}
		.card {
			grid-template-columns: 1fr;
			justify-items: center;
			text-align: center;
			row-gap: 6px;
			padding: 14px 8px 10px;
			border-radius: 14px;
		}
		.id {
			align-items: center;
			width: 100%;
		}
		.id strong {
			max-width: 100%;
			font-size: 13px;
		}
		.id span,
		.unit,
		.spark {
			display: none;
		}
		.val {
			align-items: center;
		}
		.big {
			font-size: 19px;
		}
		.place {
			top: 6px;
			left: 8px;
		}
	}
</style>
