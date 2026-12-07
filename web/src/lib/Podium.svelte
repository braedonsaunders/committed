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
	const ORDER = [2, 1, 3];
	const m = $derived(metric(by));

	function spot(e: PointerEvent) {
		const el = e.currentTarget as HTMLElement;
		const r = el.getBoundingClientRect();
		const x = (e.clientX - r.left) / r.width, y = (e.clientY - r.top) / r.height;
		el.style.setProperty('--mx', `${x * 100}%`);
		el.style.setProperty('--my', `${y * 100}%`);
		el.style.setProperty('--rx', `${(0.5 - y) * 6}deg`);
		el.style.setProperty('--ry', `${(x - 0.5) * 8}deg`);
	}
	function unspot(e: PointerEvent) {
		const el = e.currentTarget as HTMLElement;
		el.style.setProperty('--rx', '0deg');
		el.style.setProperty('--ry', '0deg');
	}
</script>

<div class="podium">
	{#each top as u, i (u.login)}
		<button
			class="card p{i + 1}"
			style="order:{ORDER[i]}; --metal:{METAL[i]}; --d:{i * 90}ms"
			animate:flip={{ duration: 700, easing: quintOut }}
			onpointermove={spot}
			onpointerleave={unspot}
			onclick={() => onpick(u.login)}
		>
			<span class="glow"></span>
			<span class="numeral num">{i + 1}</span>
			<div class="who">
				<Avatar login={u.login} name={u.name} src={u.avatar} size={i === 0 ? 76 : 62} ring={METAL[i]} />
				<div class="id">
					<strong>{u.name ?? u.login}</strong>
					<span>@{u.login}</span>
				</div>
			</div>
			<div class="val">
				<span class="big"><Counter value={u[by] as number} key={by} /></span>
				<span class="unit">{m.unit}</span>
			</div>
			<div class="spark">
				<Sparkline values={u.weeks} width={260} height={36} color={METAL[i]} delay={300 + i * 120} />
			</div>
			<div class="chips">
				{#each (['commits', 'merged', 'repos', 'reviews'] as const).filter((k) => k !== by).slice(0, 3) as k}
					<span><b class="num">{(u[k] as number).toLocaleString('en-US')}</b> {metric(k).short.toLowerCase()}</span>
				{/each}
			</div>
		</button>
	{/each}
</div>

<style>
	.podium {
		display: grid;
		grid-template-columns: 1fr 1.08fr 1fr;
		gap: 16px;
		align-items: end;
		perspective: 1200px;
	}
	.card {
		position: relative;
		text-align: left;
		display: flex;
		flex-direction: column;
		gap: 18px;
		padding: 22px 22px 18px;
		border-radius: 22px;
		background:
			radial-gradient(600px circle at var(--mx, 50%) var(--my, 0%), color-mix(in oklab, var(--metal) 9%, transparent), transparent 45%),
			linear-gradient(180deg, rgba(255, 255, 255, 0.045), rgba(255, 255, 255, 0.012));
		border: 1px solid var(--line);
		overflow: hidden;
		transform: rotateX(var(--rx, 0deg)) rotateY(var(--ry, 0deg));
		transition: transform 400ms var(--ease), border-color 300ms, box-shadow 400ms;
		animation: rise 900ms var(--ease) var(--d) both;
		isolation: isolate;
	}
	.card:hover {
		border-color: color-mix(in oklab, var(--metal) 35%, transparent);
		box-shadow: 0 30px 80px -40px color-mix(in oklab, var(--metal) 60%, transparent);
	}
	.card::before {
		content: '';
		position: absolute;
		inset: 0 0 auto;
		height: 1px;
		background: linear-gradient(90deg, transparent, var(--metal), transparent);
		opacity: 0.7;
	}
	.p1 {
		padding-top: 30px;
		padding-bottom: 24px;
	}
	.glow {
		position: absolute;
		z-index: -1;
		width: 240px;
		height: 240px;
		top: -120px;
		left: 50%;
		translate: -50% 0;
		border-radius: 50%;
		background: var(--metal);
		filter: blur(80px);
		opacity: 0.16;
	}
	.numeral {
		position: absolute;
		right: 14px;
		top: -14px;
		font-size: 128px;
		font-weight: 700;
		line-height: 1;
		color: transparent;
		-webkit-text-stroke: 1px color-mix(in oklab, var(--metal) 30%, transparent);
		letter-spacing: -0.06em;
		z-index: -1;
	}
	.who {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.id {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.id strong {
		font-size: 16px;
		font-weight: 600;
		letter-spacing: -0.01em;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.id span {
		color: var(--muted);
		font-size: 13px;
	}
	.val {
		display: flex;
		align-items: baseline;
		gap: 8px;
	}
	.big {
		font-size: 38px;
		font-weight: 600;
		letter-spacing: -0.04em;
		line-height: 1;
	}
	.p1 .big {
		font-size: 46px;
	}
	.unit {
		color: var(--muted);
		font-size: 13px;
	}
	.spark :global(svg) {
		width: 100%;
		height: 36px;
	}
	.chips {
		display: flex;
		gap: 14px;
		color: var(--dim);
		font-size: 12px;
		flex-wrap: wrap;
	}
	.chips b {
		color: var(--muted);
		font-weight: 500;
	}
	@keyframes rise {
		from {
			opacity: 0;
			translate: 0 24px;
			filter: blur(6px);
		}
	}
	@media (max-width: 820px) {
		.podium {
			grid-template-columns: 1fr;
		}
		.card {
			order: 0 !important;
		}
	}
</style>
