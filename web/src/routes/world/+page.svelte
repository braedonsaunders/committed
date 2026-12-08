<script lang="ts">
	import { fade, fly } from 'svelte/transition';
	import { quintOut } from 'svelte/easing';
	import Globe from '#lib/Globe.svelte';
	import type { Arc } from '#lib/Globe.svelte';
	import Counter from '#lib/Counter.svelte';
	import Seo from '#lib/Seo.svelte';
	import { locationPath } from '#lib/data';

	let { data } = $props();
	const W = $derived(data.world);
	const C = $derived(W.countries);

	type Sel = { kind: 'country'; ci: number } | { kind: 'repo'; ri: number } | null;
	let sel = $state<Sel>(null);
	let hovered = $state(-1);
	let focus = $state<{ lat: number; lon: number; at: number } | null>(null);

	const DEFAULT_ARCS = 150;
	const links = $derived(W.pairs.map(([a, b, w, via]) => ({ a, b, w, via })));
	const degree = $derived.by(() => {
		const d = C.map(() => 0);
		for (const l of links) (d[l.a]++, d[l.b]++);
		return d;
	});

	const view = $derived.by((): { arcs: Arc[]; lit: Set<number> | null } => {
		if (sel?.kind === 'country') {
			const ci = sel.ci;
			const mine = links.filter((l) => l.a === ci || l.b === ci);
			return { arcs: mine, lit: new Set([ci, ...mine.map((l) => (l.a === ci ? l.b : l.a))]) };
		}
		if (sel?.kind === 'repo') {
			const cs = W.repos[sel.ri].cs;
			const [hub, hw] = cs[0];
			return { arcs: cs.slice(1).map(([ci, w]) => ({ a: hub, b: ci, w: Math.min(w, hw) })), lit: new Set(cs.map(([ci]) => ci)) };
		}
		return { arcs: links.slice(0, DEFAULT_ARCS), lit: null };
	});

	function pickCountry(ci: number) {
		if (ci < 0) return void (sel = null);
		sel = sel?.kind === 'country' && sel.ci === ci ? null : { kind: 'country', ci };
		if (sel) focus = { lat: C[ci].lat, lon: C[ci].lon, at: Date.now() };
	}
	function pickRepo(ri: number) {
		sel = sel?.kind === 'repo' && sel.ri === ri ? null : { kind: 'repo', ri };
		if (sel) {
			const hub = W.repos[ri].cs[0][0];
			focus = { lat: C[hub].lat, lon: C[hub].lon, at: Date.now() };
		}
	}

	const partners = $derived.by(() => {
		if (sel?.kind !== 'country') return [];
		const ci = sel.ci;
		return links
			.filter((l) => l.a === ci || l.b === ci)
			.slice(0, 8)
			.map((l) => ({ ci: l.a === ci ? l.b : l.a, w: l.w, via: l.via.map(([ri]) => W.repos[ri]?.name).filter(Boolean) }));
	});
	const constellations = $derived(W.repos.slice(0, 14).map((r, ri) => ({ ...r, ri })));
	const strongest = $derived(links.slice(0, 6));
	const mostConnected = $derived(
		C.map((c, ci) => ({ c, ci, d: degree[ci] }))
			.sort((a, b) => b.d - a.d)
			.slice(0, 6)
	);

	const nf = (n: number) => (n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1e4 ? Math.round(n / 1e3) + 'k' : n.toLocaleString('en-US'));
	const short = (name: string) => name.split('/')[1] ?? name;
</script>

<Seo
	title="The world ships together: countries linked by the GitHub repos they build | committed"
	description="An interactive globe of {W.totals.links.toLocaleString('en-US')} links between {W.totals.countries} countries whose developers commit to the same open-source repositories."
	path="/world"
	noindex
/>

<section class="world">
	<div class="copy" in:fly={{ y: 16, duration: 900, easing: quintOut }}>
		<p class="eyebrow">Built together</p>
		<h1>The world <br />ships together.</h1>
		<p class="lede">Every arc is two countries committing to the same repositories this year. Drag the globe, tap a country, or pick a project.</p>
		<div class="totals">
			<div><span class="v num"><Counter value={W.totals.links} duration={1800} /></span><span class="k">links</span></div>
			<div><span class="v num"><Counter value={W.totals.countries} duration={1800} /></span><span class="k">countries</span></div>
			<div><span class="v num"><Counter value={W.totals.repos} duration={1800} /></span><span class="k">shared repos</span></div>
		</div>
	</div>

	<div class="stage">
		<Globe countries={C} dots={W.dots} arcs={view.arcs} lit={view.lit} {focus} bind:hovered onpick={pickCountry} />
	</div>

	<aside class="panel">
		{#key sel ? (sel.kind === 'country' ? 'c' + sel.ci : 'r' + sel.ri) : 'none'}
			<div class="inner" in:fly={{ y: 10, duration: 400, easing: quintOut }}>
				{#if sel?.kind === 'country'}
					{@const c = C[sel.ci]}
					<button class="back" onclick={() => (sel = null)}>← Everyone</button>
					<h2 class="place"><span class="flag">{c.flag}</span>{c.name}</h2>
					<p class="sub num">{nf(c.devs)} developers · {nf(c.commits)} commits · {nf(c.merged)} merged PRs</p>
					<h3>Builds most with</h3>
					{#if partners.length}
						<ul class="rows">
							{#each partners as p, i}
								<li style="--d:{i * 45}ms">
									<button class="row" onclick={() => pickCountry(p.ci)} onmouseenter={() => (hovered = p.ci)} onmouseleave={() => (hovered = -1)}>
										<span class="who">{C[p.ci].flag} {C[p.ci].name}</span>
										<span class="via">{p.via.slice(0, 3).map(short).join(' · ')}</span>
									</button>
								</li>
							{/each}
						</ul>
					{:else}
						<p class="muted">No shared repositories with other ranked countries yet.</p>
					{/if}
					<a class="cta" href={locationPath(c.slug)}>{c.name} leaderboard →</a>
				{:else if sel?.kind === 'repo'}
					{@const r = W.repos[sel.ri]}
					{@const top = r.cs[0][1]}
					<button class="back" onclick={() => (sel = null)}>← Everyone</button>
					<h2 class="repo"><a href="https://github.com/{r.name}" target="_blank" rel="noopener">{r.name}</a></h2>
					<p class="sub num">{r.cs.length} countries{#if r.stars} · ★ {nf(r.stars)}{/if}</p>
					<ul class="bars">
						{#each r.cs.slice(0, 12) as [ci, w], i}
							<li style="--d:{i * 40}ms">
								<button class="bar" onclick={() => pickCountry(ci)} onmouseenter={() => (hovered = ci)} onmouseleave={() => (hovered = -1)}>
									<span class="who">{C[ci].flag} {C[ci].name}</span>
									<span class="n num">{nf(w)}</span>
									<i style="width:{Math.max(4, (w / top) * 100)}%"></i>
								</button>
							</li>
						{/each}
					</ul>
				{:else}
					<h3>Constellations</h3>
					<p class="muted">Projects with contributors in the most countries.</p>
					<div class="chips">
						{#each constellations as r}
							<button class="chip" onclick={() => pickRepo(r.ri)} title={r.name}>{short(r.name)}<span class="num">{r.cs.length}</span></button>
						{/each}
					</div>
					<h3>Strongest links</h3>
					<ul class="rows">
						{#each strongest as l, i}
							<li style="--d:{i * 45}ms">
								<button class="row" onclick={() => pickCountry(l.a)}>
									<span class="who">{C[l.a].flag} {C[l.a].name} <em>⟷</em> {C[l.b].flag} {C[l.b].name}</span>
									<span class="via">{l.via.slice(0, 3).map(([ri]) => short(W.repos[ri]?.name ?? '')).join(' · ')}</span>
								</button>
							</li>
						{/each}
					</ul>
					<h3>Most connected</h3>
					<div class="chips">
						{#each mostConnected as m}
							<button class="chip" onclick={() => pickCountry(m.ci)}>{m.c.flag} {m.c.name}<span class="num">{m.d}</span></button>
						{/each}
					</div>
				{/if}
			</div>
		{/key}
	</aside>
</section>

<style>
	.world {
		position: relative;
		display: grid;
		grid-template-columns: minmax(240px, 0.8fr) minmax(0, 1.7fr) minmax(280px, 0.9fr);
		gap: 24px;
		align-items: center;
		max-width: 1440px;
		margin: 0 auto;
		padding: 24px 32px 48px;
		min-height: calc(100vh - 64px);
	}
	.eyebrow {
		color: var(--accent);
		font-size: 13px;
		margin: 0;
	}
	h1 {
		font-size: clamp(40px, 4.6vw, 68px);
		font-weight: 650;
		letter-spacing: -0.055em;
		line-height: 0.95;
		margin: 14px 0 18px;
		background: linear-gradient(180deg, #0b0c0f 40%, color-mix(in oklab, var(--accent) 75%, #0b0c0f) 150%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
	.lede {
		color: var(--muted);
		font-size: 15.5px;
		line-height: 1.6;
		margin: 0;
		max-width: 320px;
	}
	.totals {
		display: flex;
		gap: 28px;
		margin-top: 28px;
	}
	.totals div {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.totals .v {
		font-size: 24px;
		font-weight: 600;
		letter-spacing: -0.03em;
	}
	.totals .k {
		font-size: 11px;
		color: var(--dim);
		text-transform: uppercase;
		letter-spacing: 0.08em;
	}
	.stage {
		height: min(760px, calc(100vh - 120px));
		min-height: 460px;
	}
	.panel {
		align-self: center;
		max-height: min(760px, calc(100vh - 120px));
		overflow-y: auto;
		scrollbar-width: none;
		padding: 20px;
		border-radius: 18px;
		background: rgba(255, 255, 255, 0.72);
		border: 1px solid var(--line);
		box-shadow: 0 1px 2px rgba(15, 20, 30, 0.04), 0 18px 50px -24px rgba(15, 20, 30, 0.2);
		backdrop-filter: blur(16px);
	}
	h3 {
		font-size: 11px;
		text-transform: uppercase;
		letter-spacing: 0.1em;
		color: var(--dim);
		font-weight: 500;
		margin: 22px 0 10px;
	}
	.inner > h3:first-child {
		margin-top: 0;
	}
	.muted {
		color: var(--dim);
		font-size: 12.5px;
		margin: -4px 0 12px;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		height: 30px;
		padding: 0 11px;
		border-radius: 999px;
		border: 1px solid var(--line);
		background: var(--surface);
		font-size: 12.5px;
		color: var(--text);
		transition: border-color 200ms, transform 200ms var(--spring);
	}
	.chip span {
		color: var(--accent);
		font-size: 11.5px;
		font-weight: 600;
	}
	.chip:hover {
		border-color: color-mix(in oklab, var(--accent) 50%, var(--line));
		transform: translateY(-1px);
	}
	.rows,
	.bars {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.rows li,
	.bars li {
		animation: rise 500ms var(--ease) var(--d) both;
	}
	.row {
		width: 100%;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 8px 10px;
		border-radius: 10px;
		text-align: left;
		transition: background 200ms;
	}
	.row:hover,
	.bar:hover {
		background: var(--panel);
	}
	.who {
		font-size: 13.5px;
		font-weight: 550;
	}
	.who em {
		font-style: normal;
		color: var(--accent);
		margin: 0 2px;
	}
	.via {
		font-size: 12px;
		color: var(--dim);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.back {
		font-size: 12.5px;
		color: var(--dim);
		margin-bottom: 10px;
	}
	.back:hover {
		color: var(--text);
	}
	.place,
	.repo {
		margin: 0;
		font-size: 26px;
		font-weight: 650;
		letter-spacing: -0.035em;
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.repo {
		font-size: 19px;
		word-break: break-all;
	}
	.repo a {
		color: var(--text);
	}
	.repo a:hover {
		color: var(--accent);
	}
	.flag {
		font-size: 26px;
	}
	.sub {
		color: var(--muted);
		font-size: 13px;
		margin: 6px 0 0;
	}
	.bar {
		position: relative;
		width: 100%;
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 8px 10px 12px;
		border-radius: 10px;
		text-align: left;
	}
	.bar .n {
		font-size: 12.5px;
		color: var(--muted);
	}
	.bar i {
		position: absolute;
		left: 10px;
		bottom: 5px;
		height: 3px;
		max-width: calc(100% - 20px);
		border-radius: 3px;
		background: linear-gradient(90deg, var(--accent), color-mix(in oklab, var(--accent) 40%, transparent));
		transform-origin: left;
		animation: bar 900ms var(--ease) var(--d) both;
	}
	.cta {
		display: inline-flex;
		margin-top: 18px;
		font-size: 13px;
		font-weight: 550;
		color: var(--accent);
	}
	@keyframes rise {
		from {
			opacity: 0;
			translate: 0 6px;
		}
	}
	@keyframes bar {
		from {
			transform: scaleX(0);
		}
	}
	@media (max-width: 1100px) {
		.world {
			grid-template-columns: 1fr;
			padding: 20px 20px 40px;
			gap: 8px;
		}
		.copy {
			text-align: center;
		}
		h1 br {
			display: none;
		}
		.lede {
			margin: 0 auto;
			max-width: 520px;
		}
		.totals {
			justify-content: center;
		}
		.stage {
			height: min(92vw, 620px);
			min-height: 0;
		}
		.panel {
			max-height: none;
		}
	}
</style>
