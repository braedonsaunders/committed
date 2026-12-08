<script lang="ts">
	import { flip } from 'svelte/animate';
	import { fly, fade, slide } from 'svelte/transition';
	import { quintOut, cubicOut } from 'svelte/easing';
	import { onMount, tick } from 'svelte';
	import { replaceState } from '$app/navigation';
	import HeatField from '#lib/HeatField.svelte';
	import Podium from '#lib/Podium.svelte';
	import Row from '#lib/Row.svelte';
	import Counter from '#lib/Counter.svelte';
	import type { MetricKey, Ranked, ScoreInput } from '#lib/data';
	import { METRICS, MORE, PRIMARY, RECIPES, SCORE_INPUTS, full, langColor, metric, percentiles, rank } from '#lib/data';

	let { data } = $props();
	const loc = $derived(data.location);

	let by: MetricKey = $state('score');
	let recipeId = $state('balanced');
	let weights = $state<Partial<Record<ScoreInput, number>>>({ ...RECIPES[0].weights });
	let tuning = $state(false);
	let q = $state('');
	let langs = $state<string[]>([]);
	let hideFarms = $state(false);
	let openLogin = $state<string | null>(null);
	let limit = $state(50);
	let moreOpen = $state(false);

	const m = $derived(metric(by));
	const pct = $derived(percentiles(loc.users));

	const pool = $derived.by(() => {
		let us = loc.users;
		if (langs.length) us = us.filter((u) => u.langs.some((l) => langs.includes(l)));
		return us;
	});
	const ranked = $derived.by(() => {
		let rows = rank(pool, pct, weights, by);
		if (hideFarms) {
			rows = rows.filter((r) => !r.farm);
			rows.forEach((r, i) => (r.rank = i + 1));
		}
		return rows;
	});
	const visible = $derived.by(() => {
		const n = q.trim().toLowerCase();
		const rows = n ? ranked.filter((r) => r.login.toLowerCase().includes(n) || (r.name ?? '').toLowerCase().includes(n)) : ranked;
		return rows.slice(0, n ? 200 : limit);
	});
	const max = $derived(Math.max(1, ...ranked.map((r) => r[by] as number)));
	const farms = $derived(loc.users.filter((u) => u.focus >= 0.9 && (u.topRepos[0]?.stars ?? 0) < 5 && u.commits > 5000).length);

	// every user's rank on every metric, for the detail panel
	const ranksBy = $derived.by(() => {
		const out = new Map<string, Record<string, number>>();
		for (const u of ranked) out.set(u.login, {});
		for (const k of ['commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars', 'followers'] as const) {
			[...ranked].sort((a, b) => b[k] - a[k]).forEach((u, i) => (out.get(u.login)![k] = i + 1));
		}
		return out;
	});

	const topLangs = $derived.by(() => {
		const c = new Map<string, number>();
		for (const u of loc.users) for (const l of u.langs) c.set(l, (c.get(l) ?? 0) + 1);
		return [...c.entries()].sort((a, b) => b[1] - a[1]).slice(0, 9).map(([l]) => l);
	});

	const totals = $derived({
		commits: loc.users.reduce((a, u) => a + u.commits, 0),
		merged: loc.users.reduce((a, u) => a + u.merged, 0),
		reviews: loc.users.reduce((a, u) => a + u.reviews, 0),
		repos: loc.users.reduce((a, u) => a + u.repos, 0)
	});

	// the page's accent follows the metric you're looking at
	$effect(() => {
		document.documentElement.style.setProperty('--accent', m.hue);
	});
	onMount(() => {
		const p = new URLSearchParams(location.search);
		const b = p.get('by') as MetricKey | null;
		if (b && METRICS.some((x) => x.key === b)) by = b;
		const r = p.get('recipe');
		const rec = RECIPES.find((x) => x.id === r);
		if (rec) pickRecipe(rec.id);
		return () => document.documentElement.style.removeProperty('--accent');
	});
	function syncUrl() {
		const u = new URL(location.href);
		by === 'score' ? u.searchParams.delete('by') : u.searchParams.set('by', by);
		recipeId === 'balanced' || recipeId === 'custom' ? u.searchParams.delete('recipe') : u.searchParams.set('recipe', recipeId);
		try {
			replaceState(u, {});
		} catch {}
	}

	function choose(k: MetricKey) {
		by = k;
		moreOpen = false;
		if (k !== 'score') tuning = false;
		syncUrl();
	}
	function pickRecipe(id: string) {
		const r = RECIPES.find((x) => x.id === id)!;
		recipeId = id;
		weights = { ...r.weights };
		syncUrl();
	}
	function setWeight(k: ScoreInput, v: number) {
		weights = { ...weights, [k]: v };
		recipeId = 'custom';
	}
	function toggleLang(l: string) {
		langs = langs.includes(l) ? langs.filter((x) => x !== l) : [...langs, l];
	}
	async function pick(login: string) {
		openLogin = login;
		await tick();
		document.getElementById(`u-${login}`)?.scrollIntoView({ behavior: 'smooth', block: 'center' });
	}

	// sliding pill under the active metric
	let tabs: HTMLElement | undefined = $state();
	let pill = $state({ x: 0, w: 0, ready: false });
	function placePill() {
		if (!tabs) return;
		const el = tabs.querySelector<HTMLElement>('[data-active="true"]');
		if (!el) {
			pill = { ...pill, ready: false };
			return;
		}
		pill = { x: el.offsetLeft, w: el.offsetWidth, ready: true };
	}
	$effect(() => {
		void by;
		tick().then(placePill);
	});

	const kindLabel = $derived(loc.kind === 'world' ? 'Global' : loc.kind === 'city' ? 'City' : loc.kind === 'region' ? 'Region' : 'Country');
	const generatedAgo = $derived.by(() => {
		const h = Math.max(1, Math.round((Date.now() - new Date(loc.generated).getTime()) / 3600000));
		return h < 24 ? `${h}h ago` : `${Math.round(h / 24)}d ago`;
	});
</script>

<svelte:window onresize={placePill} />
<svelte:head>
	<title>{loc.name} · committed</title>
	<meta name="description" content="The most active GitHub developers in {loc.name}, ranked by commits, merged PRs, reviews, reach and more. Uncapped." />
</svelte:head>

<section class="hero">
	<div class="field"><HeatField intensity={0.9} /></div>
	<div class="wrap inner">
		<div class="left">
		<div class="kicker" in:fade={{ duration: 600 }}>
			<span class="flag">{loc.flag}</span>
			<span>{kindLabel}{#if loc.parent} · {loc.parent}{/if}</span>
			<span class="dot"></span>
			<span>{full(loc.cohort)} most-followed devs · ≥ {loc.minFollowers} followers</span>
			{#if loc.preview}<span class="preview"><i></i>Preview · fictional data</span>{/if}
		</div>
		<h1>{loc.name}</h1>
		<p class="lede">
			Ranked by
			<span class="swap">
				{#key by}
					<span class="word" in:fly={{ y: 18, duration: 500, easing: quintOut }} out:fly={{ y: -18, duration: 300, easing: cubicOut }}>{m.label.toLowerCase()}</span>
				{/key}
			</span>
			— no caps, nobody hidden.
		</p>
		</div>
		<div class="kpis">
			<div><span class="v"><Counter value={totals.commits} duration={1800} /></span><span class="k">commits</span></div>
			<div><span class="v"><Counter value={totals.merged} duration={1800} /></span><span class="k">merged PRs</span></div>
			<div><span class="v"><Counter value={totals.reviews} duration={1800} /></span><span class="k">reviews</span></div>
			<div><span class="v"><Counter value={totals.repos} duration={1800} /></span><span class="k">repos touched</span></div>
		</div>
	</div>
</section>

<section class="wrap podium-wrap">
	<Podium top={ranked.slice(0, 3)} {by} onpick={pick} />
</section>

<div class="controls">
	<div class="wrap">
		<div class="tabrow">
		<div class="tabs" bind:this={tabs} role="tablist">
			<span class="pill" class:ready={pill.ready} style="transform: translateX({pill.x}px); width:{pill.w}px"></span>
			{#each PRIMARY as k}
				<button role="tab" data-active={by === k} aria-selected={by === k} onclick={() => choose(k)} style="--h:{metric(k).hue}">
					<i></i>{metric(k).label}
				</button>
			{/each}
		</div>
			<div class="more">
				<button role="tab" data-active={MORE.includes(by)} aria-selected={MORE.includes(by)} onclick={() => (moreOpen = !moreOpen)}>
					{MORE.includes(by) ? m.label : 'More'}
					<svg width="10" height="10" viewBox="0 0 10 10"><path d="M2 3.5 5 6.5 8 3.5" stroke="currentColor" fill="none" stroke-width="1.4" stroke-linecap="round" /></svg>
				</button>
				{#if moreOpen}
					<div class="menu" transition:fly={{ y: -6, duration: 180 }}>
						{#each MORE as k}
							<button onclick={() => choose(k)} class:on={by === k}><i style="background:{metric(k).hue}"></i>{metric(k).label}</button>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		<div class="filters">
			<label class="search">
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
				<input bind:value={q} placeholder="Find someone" spellcheck="false" />
			</label>
			<div class="langs">
				{#each topLangs as l}
					<button class="chip" class:on={langs.includes(l)} onclick={() => toggleLang(l)} style="--c:{langColor(l)}"><i></i>{l}</button>
				{/each}
				{#if langs.length}<button class="clear" onclick={() => (langs = [])} transition:fade={{ duration: 150 }}>Clear</button>{/if}
			</div>
			<button class="toggle" class:on={hideFarms} onclick={() => (hideFarms = !hideFarms)} title="Hide accounts with 90%+ of their commits in one starless repository">
				<span class="sw"><span></span></span>
				Hide single-repo farms <span class="count num">{farms}</span>
			</button>
		</div>

		{#if by === 'score'}
			<div class="recipe" transition:slide={{ duration: 350, easing: quintOut }}>
				<span class="label">Recipe</span>
				{#each RECIPES as r}
					<button class="rc" class:on={recipeId === r.id} onclick={() => pickRecipe(r.id)} title={r.blurb}>{r.label}</button>
				{/each}
				{#if recipeId === 'custom'}<span class="rc on custom" in:fade>Custom</span>{/if}
				<button class="tune" class:on={tuning} onclick={() => (tuning = !tuning)}>
					<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0" /><circle cx="16" cy="6" r="2" /><circle cx="10" cy="12" r="2" /><circle cx="18" cy="18" r="2" /></svg>
					Tune
				</button>
			</div>
			{#if tuning}
				<div class="sliders" transition:slide={{ duration: 400, easing: quintOut }}>
					{#each SCORE_INPUTS as k}
						<label class="slider" style="--h:{metric(k).hue}; --v:{(weights[k] ?? 0) / 60}">
							<span class="sk">{metric(k).label}</span>
							<input type="range" min="0" max="60" step="1" value={weights[k] ?? 0} oninput={(e) => setWeight(k, +e.currentTarget.value)} />
							<span class="sv num">{weights[k] ?? 0}</span>
						</label>
					{/each}
				</div>
			{/if}
		{/if}
	</div>
</div>

<section class="wrap board">
	<div class="head">
		<span>{m.hint}</span>
		<span class="num">{ranked.length} ranked{#if langs.length} · {langs.join(', ')}{/if}</span>
	</div>
	<div class="list" role="list">
		{#each visible as u, i (u.login)}
			<div id="u-{u.login}" animate:flip={{ duration: 650, easing: quintOut }}>
				<Row {u} {by} {max} index={i} open={openLogin === u.login} ranks={ranksBy.get(u.login) ?? {}} ontoggle={() => (openLogin = openLogin === u.login ? null : u.login)} />
			</div>
		{:else}
			<div class="empty" in:fade>Nobody matches that. Try fewer filters.</div>
		{/each}
	</div>
	{#if !q && limit < ranked.length}
		<button class="moreBtn" onclick={() => (limit += 50)}>
			Show more <span class="num">{Math.min(50, ranked.length - limit)}</span>
		</button>
	{/if}
	<p class="stamp num">Refreshed {generatedAgo} · rolling 12 months · data from GitHub's public API</p>
</section>

<style>
	.hero {
		position: relative;
		padding: 28px 0 22px;
		overflow: hidden;
	}
	.field {
		position: absolute;
		inset: -64px 0 0;
	}
	.inner {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		align-items: end;
		gap: 32px;
	}
	.kicker {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
		color: var(--muted);
		font-size: 13px;
	}
	.flag {
		font-size: 18px;
	}
	.dot {
		width: 3px;
		height: 3px;
		border-radius: 50%;
		background: var(--dim);
	}
	.preview {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		margin-left: 6px;
		padding: 3px 10px;
		border-radius: 999px;
		font-size: 11.5px;
		color: var(--accent);
		border: 1px solid color-mix(in oklab, var(--accent) 30%, transparent);
		background: color-mix(in oklab, var(--accent) 8%, transparent);
	}
	.preview i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--accent);
		animation: pulse 2s ease-in-out infinite;
	}
	@keyframes pulse {
		50% {
			opacity: 0.3;
			transform: scale(0.7);
		}
	}
	h1 {
		margin: 12px 0 8px;
		font-size: clamp(44px, 6.4vw, 76px);
		font-weight: 650;
		letter-spacing: -0.055em;
		line-height: 0.92;
		background: linear-gradient(180deg, #0b0c0f 35%, color-mix(in oklab, var(--accent) 70%, #0b0c0f) 140%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		animation: title 1.1s var(--ease) both;
	}
	@keyframes title {
		from {
			opacity: 0;
			letter-spacing: -0.02em;
			filter: blur(14px);
			translate: 0 20px;
		}
	}
	.lede {
		margin: 0;
		font-size: clamp(15px, 1.5vw, 17px);
		color: var(--muted);
		letter-spacing: -0.01em;
		display: flex;
		align-items: baseline;
		gap: 0.35em;
		flex-wrap: wrap;
	}
	.swap {
		position: relative;
		display: inline-grid;
		color: var(--text);
		font-weight: 550;
	}
	.swap .word {
		grid-area: 1 / 1;
		white-space: nowrap;
		background: linear-gradient(90deg, var(--text), var(--accent));
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
	.kpis {
		display: grid;
		grid-template-columns: repeat(4, auto);
		gap: 6px 36px;
		padding-bottom: 6px;
	}
	.kpis div {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.kpis .v {
		font-size: 24px;
		font-weight: 600;
		letter-spacing: -0.03em;
	}
	.kpis .k {
		font-size: 11px;
		color: var(--dim);
		text-transform: uppercase;
		letter-spacing: 0.08em;
	}

	.podium-wrap {
		position: relative;
		margin-top: 6px;
	}

	.controls {
		position: sticky;
		top: 64px;
		z-index: 30;
		margin-top: 24px;
		padding: 14px 0 12px;
		background: linear-gradient(180deg, rgba(250, 250, 248, 0.9), rgba(250, 250, 248, 0.78));
		backdrop-filter: blur(18px) saturate(1.4);
		border-block: 1px solid var(--line);
	}
	.tabs {
		position: relative;
		display: flex;
		gap: 2px;
		padding: 4px;
		border-radius: 14px;
		background: var(--panel);
		border: 1px solid var(--line);
		width: max-content;
		max-width: 100%;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.tabrow {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.more > button {
		border: 1px solid var(--line);
		background: var(--panel);
		height: 44px !important;
		border-radius: 14px !important;
	}
	.more > button[data-active='true'] {
		border-color: color-mix(in oklab, var(--accent) 50%, transparent);
		box-shadow: 0 8px 24px -12px var(--accent);
	}
	.tabs > button,
	.more > button {
		position: relative;
		z-index: 1;
		display: inline-flex;
		align-items: center;
		gap: 8px;
		height: 34px;
		padding: 0 14px;
		border-radius: 10px;
		font-size: 13.5px;
		font-weight: 500;
		color: var(--muted);
		white-space: nowrap;
		transition: color 250ms;
	}
	.tabs > button i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--h);
		opacity: 0.5;
		transition: opacity 250ms, box-shadow 250ms;
	}
	.tabs > button:hover,
	.more > button:hover {
		color: var(--text);
	}
	.tabs > button[data-active='true'],
	.more > button[data-active='true'] {
		color: var(--text);
	}
	.tabs > button[data-active='true'] i {
		opacity: 1;
		box-shadow: 0 0 10px var(--h);
	}
	.pill {
		position: absolute;
		top: 4px;
		left: 0;
		height: 34px;
		border-radius: 10px;
		background: linear-gradient(180deg, rgba(15, 20, 30, 0.090), rgba(15, 20, 30, 0.055));
		box-shadow: inset 0 1px 0 rgba(15, 20, 30, 0.088), 0 8px 24px -10px var(--accent), inset 0 -1px 0 color-mix(in oklab, var(--accent) 60%, transparent);
		opacity: 0;
	}
	.pill.ready {
		opacity: 1;
		transition: transform 500ms var(--spring), width 500ms var(--spring), opacity 300ms;
	}
	.more {
		position: relative;
	}
	.menu {
		position: absolute;
		top: calc(100% + 8px);
		left: 0;
		min-width: 180px;
		padding: 6px;
		border-radius: 12px;
		background: rgba(255, 255, 255, 0.96);
		border: 1px solid var(--line-2);
		box-shadow: 0 20px 60px -10px rgba(20, 28, 45, 0.16);
		backdrop-filter: blur(20px);
		z-index: 50;
	}
	.menu button {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px;
		border-radius: 8px;
		font-size: 13px;
		color: var(--muted);
		text-align: left;
	}
	.menu button:hover,
	.menu button.on {
		background: var(--panel-2);
		color: var(--text);
	}
	.menu i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
	}

	.filters {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-top: 12px;
		flex-wrap: wrap;
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		height: 32px;
		padding: 0 12px;
		border-radius: 10px;
		border: 1px solid var(--line);
		background: var(--panel);
		color: var(--dim);
		transition: border-color 200ms;
	}
	.search:focus-within {
		border-color: color-mix(in oklab, var(--accent) 50%, transparent);
		box-shadow: 0 0 0 4px color-mix(in oklab, var(--accent) 10%, transparent);
	}
	.search input {
		background: none;
		border: 0;
		outline: 0;
		width: 140px;
		font-size: 13px;
	}
	.search input::placeholder {
		color: var(--dim);
	}
	.langs {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
		flex: 1;
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		height: 28px;
		padding: 0 10px;
		border-radius: 999px;
		font-size: 12.5px;
		color: var(--muted);
		border: 1px solid var(--line);
		transition: all 200ms var(--ease);
	}
	.chip i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--c);
	}
	.chip:hover {
		color: var(--text);
		border-color: var(--line-2);
	}
	.chip.on {
		color: var(--text);
		border-color: color-mix(in oklab, var(--c) 60%, transparent);
		background: color-mix(in oklab, var(--c) 14%, transparent);
		box-shadow: 0 0 20px -6px var(--c);
	}
	.clear {
		font-size: 12px;
		color: var(--dim);
		padding: 0 6px;
	}
	.clear:hover {
		color: var(--text);
	}
	.toggle {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-size: 12.5px;
		color: var(--muted);
	}
	.toggle .count {
		color: var(--dim);
		font-size: 11.5px;
	}
	.sw {
		width: 30px;
		height: 18px;
		border-radius: 999px;
		background: rgba(15, 20, 30, 0.088);
		border: 1px solid var(--line-2);
		position: relative;
		transition: background 250ms;
	}
	.sw span {
		position: absolute;
		top: 2px;
		left: 2px;
		width: 12px;
		height: 12px;
		border-radius: 50%;
		background: var(--muted);
		transition: transform 350ms var(--spring), background 250ms;
	}
	.toggle.on {
		color: var(--text);
	}
	.toggle.on .sw {
		background: color-mix(in oklab, var(--accent) 35%, transparent);
	}
	.toggle.on .sw span {
		transform: translateX(12px);
		background: white;
	}

	.recipe {
		display: flex;
		align-items: center;
		gap: 6px;
		margin-top: 12px;
		flex-wrap: wrap;
	}
	.recipe .label {
		font-size: 11px;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--dim);
		margin-right: 6px;
	}
	.rc {
		height: 28px;
		padding: 0 12px;
		border-radius: 8px;
		font-size: 12.5px;
		color: var(--muted);
		display: inline-flex;
		align-items: center;
		transition: all 200ms;
	}
	.rc:hover {
		color: var(--text);
		background: var(--panel);
	}
	.rc.on {
		color: white;
		background: var(--accent);
		font-weight: 550;
	}
	.tune {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		height: 28px;
		padding: 0 10px;
		border-radius: 8px;
		font-size: 12.5px;
		color: var(--muted);
		border: 1px solid var(--line);
	}
	.tune:hover,
	.tune.on {
		color: var(--text);
		border-color: var(--line-2);
		background: var(--panel);
	}
	.sliders {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
		gap: 12px 32px;
		padding-top: 14px;
	}
	.slider {
		display: grid;
		grid-template-columns: 82px 1fr 24px;
		align-items: center;
		gap: 10px;
		font-size: 12px;
	}
	.sk {
		color: var(--muted);
	}
	.sv {
		color: var(--text);
		text-align: right;
	}
	input[type='range'] {
		-webkit-appearance: none;
		appearance: none;
		width: 100%;
		min-width: 0;
		margin: 0;
		height: 4px;
		border-radius: 4px;
		background: linear-gradient(90deg, var(--h) calc(var(--v) * 100%), rgba(15, 20, 30, 0.088) calc(var(--v) * 100%));
		outline: none;
	}
	input[type='range']::-webkit-slider-thumb {
		-webkit-appearance: none;
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: white;
		box-shadow: 0 0 0 4px color-mix(in oklab, var(--h) 30%, transparent), 0 0 14px var(--h);
		cursor: grab;
		transition: transform 150ms var(--spring);
	}
	input[type='range']::-webkit-slider-thumb:active {
		transform: scale(1.25);
		cursor: grabbing;
	}
	input[type='range']::-moz-range-thumb {
		width: 14px;
		height: 14px;
		border: 0;
		border-radius: 50%;
		background: white;
		box-shadow: 0 0 0 4px color-mix(in oklab, var(--h) 30%, transparent), 0 0 14px var(--h);
	}

	.board {
		margin-top: 20px;
	}
	.head {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding: 8px 14px 12px;
		color: var(--dim);
		font-size: 12.5px;
	}
	.list {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.empty {
		padding: 60px;
		text-align: center;
		color: var(--dim);
	}
	.moreBtn {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 24px auto 0;
		height: 40px;
		padding: 0 20px;
		border-radius: 12px;
		border: 1px solid var(--line-2);
		background: var(--panel);
		color: var(--muted);
		font-size: 13.5px;
		transition: all 250ms var(--ease);
	}
	.moreBtn:hover {
		color: var(--text);
		border-color: color-mix(in oklab, var(--accent) 50%, transparent);
		box-shadow: 0 10px 40px -16px var(--accent);
		transform: translateY(-1px);
	}
	.moreBtn .num {
		color: var(--dim);
	}
	.stamp {
		text-align: center;
		color: var(--dim);
		font-size: 12px;
		margin-top: 36px;
	}
	@media (max-width: 900px) {
		.inner {
			grid-template-columns: 1fr;
			gap: 18px;
		}
		.kpis {
			grid-template-columns: repeat(2, auto);
			justify-content: start;
		}
	}
	@media (max-width: 640px) {
		.kpis .v {
			font-size: 20px;
		}
		.controls {
			position: relative;
			top: auto;
		}
		.filters {
			display: grid;
			grid-template-columns: 1fr auto;
		}
		.search input {
			width: 100%;
		}
		.langs {
			grid-column: 1 / -1;
			grid-row: 2;
			flex-wrap: nowrap;
			overflow-x: auto;
			scrollbar-width: none;
			mask-image: linear-gradient(90deg, black 85%, transparent);
		}
		.chip {
			flex: none;
		}
		.toggle .count {
			display: none;
		}
		.head {
			padding-inline: 4px;
		}
	}
</style>
