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
	import Seo from '#lib/Seo.svelte';
	import type { MetricKey, Ranked, ScoreInput } from '#lib/data';
	import { MORE, PRIMARY, RECIPES, SCORE_INPUTS, fmt, full, headline, headlinePre, langColor, locationPath, metric, percentiles, profilePath, rank } from '#lib/data';
	import { SITE_NAME, abs } from '#lib/site';

	let { data } = $props();
	const loc = $derived(data.location);

	let by: MetricKey = $state(data.by);
	// a real navigation (another location or metric link) resets the view; shallow URL updates don't
	$effect.pre(() => {
		by = data.by;
		void data.location.slug;
	});
	let recipeId = $state('balanced');
	let weights = $state<Partial<Record<ScoreInput, number>>>({ ...RECIPES[0].weights });
	let tuning = $state(false);
	let q = $state('');
	let langs = $state<string[]>([]);
	let hideFarms = $state(false);
	let openLogin = $state<string | null>(null);
	let limit = $state(50);
	let moreOpen = $state(false);
	let langOpen = $state(false);
	let recipeOpen = $state(false);
	// close any open menu on a click outside it
	function closePops(e: MouseEvent) {
		const el = (e.target as HTMLElement).closest('.pop');
		if (!el?.classList.contains('more')) moreOpen = false;
		if (!el?.classList.contains('lang')) langOpen = false;
		if (!el?.classList.contains('rpick')) recipeOpen = false;
	}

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
		const r = p.get('recipe');
		const rec = RECIPES.find((x) => x.id === r);
		if (rec) pickRecipe(rec.id);
		return () => document.documentElement.style.removeProperty('--accent');
	});
	function syncUrl() {
		const u = new URL(locationPath(loc.slug, by), location.origin);
		u.search = location.search;
		recipeId === 'balanced' || recipeId === 'custom' ? u.searchParams.delete('recipe') : u.searchParams.set('recipe', recipeId);
		try {
			replaceState(u, {});
		} catch {}
	}

	function choose(k: MetricKey, e?: MouseEvent) {
		if (e && (e.metaKey || e.ctrlKey || e.shiftKey || e.button === 1)) return; // let new-tab clicks through
		e?.preventDefault();
		by = k;
		moreOpen = false;
		if (k !== 'score') tuning = false;
		syncUrl();
	}
	function pickRecipe(id: string) {
		const r = RECIPES.find((x) => x.id === id)!;
		recipeId = id;
		recipeOpen = false;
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
	// year heatmaps are fetched on first expand to keep pages light
	let days = $state<Record<string, string> | null>(null);
	let daysFor = '';
	async function loadDays() {
		if (daysFor === loc.slug) return;
		daysFor = loc.slug;
		days = null;
		try {
			days = await (await fetch(`/data/days/${loc.slug}.json`)).json();
		} catch {
			daysFor = '';
		}
	}
	function toggle(login: string) {
		openLogin = openLogin === login ? null : login;
		if (openLogin) loadDays();
	}
	async function pick(login: string) {
		openLogin = login;
		loadDays();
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
	const updated = $derived(new Date(loc.generated).toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric', timeZone: 'UTC' }));
	const year = $derived(new Date(loc.generated).getUTCFullYear());

	// ---------- search ----------
	const parentLoc = $derived(loc.parent ? data.index.locations.find((l) => l.name === loc.parent) : undefined);
	const children = $derived(data.index.locations.filter((l) => l.parent === loc.name));
	const siblings = $derived(data.index.locations.filter((l) => l.slug !== loc.slug && l.kind === loc.kind && l.parent === loc.parent).slice(0, 8));
	// what the page ranks by when JS is off: always the URL's metric
	const seoRows = $derived(rank(loc.users, pct, RECIPES[0].weights, data.by));
	const seoTitle = $derived(`${headline(data.by, loc.name)} (${year}) | ${SITE_NAME}`);
	const leaders = $derived(seoRows.slice(0, 3).map((u) => u.name ?? u.login));
	// Worldwide pools every place's cohort rather than running a follower search of its own
	const whoText = $derived(loc.kind === 'world' ? `${full(loc.cohort)} GitHub developers we rank in any country or city` : `${full(loc.cohort)} most-followed GitHub developers in ${loc.name}`);
	const seoDescription = $derived(
		data.by === 'score'
			? `${leaders.join(', ')} lead the ${whoText}. Ranked by commits, merged PRs, reviews and reach, updated ${updated}. No caps.`
			: `${leaders[0]} leads ${loc.name} with ${fmt(seoRows[0]?.[data.by] as number)} ${metric(data.by).unit} in the last 12 months, ahead of ${leaders.slice(1).join(' and ')}. Full uncapped ${metric(data.by).label} ranking, updated ${updated}.`
	);
	const bestBy = $derived(
		(['commits', 'merged', 'reviews', 'reach', 'activeDays'] as MetricKey[]).map((k) => ({ k, u: [...loc.users].sort((a, b) => (b[k] as number) - (a[k] as number))[0] }))
	);
	const langCounts = $derived.by(() => {
		const c = new Map<string, number>();
		for (const u of loc.users) for (const l of u.langs) c.set(l, (c.get(l) ?? 0) + 1);
		return [...c.entries()].sort((a, b) => b[1] - a[1]).slice(0, 5);
	});
	const jsonld = $derived([
		{
			'@context': 'https://schema.org',
			'@type': 'BreadcrumbList',
			itemListElement: [
				{ '@type': 'ListItem', position: 1, name: 'committed', item: abs('/') },
				...(parentLoc ? [{ '@type': 'ListItem', position: 2, name: parentLoc.name, item: abs(locationPath(parentLoc.slug)) }] : []),
				{ '@type': 'ListItem', position: parentLoc ? 3 : 2, name: loc.name, item: abs(locationPath(loc.slug)) },
				...(data.by !== 'score' ? [{ '@type': 'ListItem', position: parentLoc ? 4 : 3, name: metric(data.by).label, item: abs(locationPath(loc.slug, data.by)) }] : [])
			]
		},
		{
			'@context': 'https://schema.org',
			'@type': 'ItemList',
			name: headline(data.by, loc.name),
			itemListOrder: 'https://schema.org/ItemListOrderDescending',
			numberOfItems: seoRows.length,
			itemListElement: seoRows.slice(0, 25).map((u, i) => ({
				'@type': 'ListItem',
				position: i + 1,
				url: abs(profilePath(u.login)),
				name: u.name ?? u.login
			}))
		},
		{
			'@context': 'https://schema.org',
			'@type': 'Dataset',
			name: `GitHub developer rankings: ${loc.name}`,
			description: `Last-12-month public GitHub activity for the ${whoText}: commits, merged pull requests, reviews, repositories, reach and active days.`,
			url: abs(locationPath(loc.slug)),
			dateModified: loc.generated,
			temporalCoverage: `${new Date(new Date(loc.generated).getTime() - 365 * 864e5).toISOString().slice(0, 10)}/${loc.generated.slice(0, 10)}`,
			spatialCoverage: { '@type': 'Place', name: loc.name },
			isAccessibleForFree: true,
			license: 'https://opensource.org/licenses/MIT',
			creator: { '@type': 'Organization', name: SITE_NAME, url: abs('/') },
			distribution: [{ '@type': 'DataDownload', encodingFormat: 'application/json', contentUrl: abs(`/data/${loc.slug}.json`) }]
		}
	]);
</script>

<svelte:window onresize={placePill} onclick={closePops} />
<Seo title={seoTitle} description={seoDescription} path={locationPath(loc.slug, data.by)} image="/og/{loc.slug}.png" noindex={!!loc.preview} {jsonld} />

<section class="hero">
	<div class="field"><HeatField intensity={0.9} /></div>
	<div class="wrap inner">
		<div class="left">
		<div class="kicker" in:fade={{ duration: 600 }}>
			<span class="flag">{loc.flag}</span>
			<nav class="crumbs" aria-label="Breadcrumb"><a href="/">All places</a>{#if parentLoc}<span>/</span><a href={locationPath(parentLoc.slug)}>{parentLoc.name}</a>{/if}<span>/</span><span aria-current="page">{kindLabel}</span></nav>
			<span class="dot"></span>
			<span class="cohort">{#if loc.kind === 'world'}{full(loc.cohort)} devs from every place{:else}{full(loc.cohort)} most-followed devs · ≥ {loc.minFollowers} followers{/if}</span>
			{#if loc.preview}<span class="preview"><i></i>Preview · fictional data</span>{/if}
		</div>
		<h1><span class="pre">{headlinePre(by, loc.name)}</span><span class="name">{loc.name}</span></h1>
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
				<a class="tab" href={locationPath(loc.slug, k)} role="tab" data-active={by === k} aria-selected={by === k} onclick={(e) => choose(k, e)} style="--h:{metric(k).hue}" title={metric(k).hint} data-sveltekit-noscroll>
					<i></i>{metric(k).label}
				</a>
			{/each}
		</div>
			<div class="more pop">
				<button role="tab" data-active={MORE.includes(by)} aria-selected={MORE.includes(by)} onclick={() => (moreOpen = !moreOpen)}>
					{MORE.includes(by) ? m.label : 'More'}
					<svg width="10" height="10" viewBox="0 0 10 10"><path d="M2 3.5 5 6.5 8 3.5" stroke="currentColor" fill="none" stroke-width="1.4" stroke-linecap="round" /></svg>
				</button>
				{#if moreOpen}
					<div class="menu" transition:fly={{ y: -6, duration: 180 }}>
						{#each MORE as k}
							<a href={locationPath(loc.slug, k)} onclick={(e) => choose(k, e)} class:on={by === k}><i style="background:{metric(k).hue}"></i>{metric(k).label}</a>
						{/each}
					</div>
				{/if}
			</div>
		</div>
	</div>
</div>

<section class="wrap board">
	<div class="filters">
		<label class="search">
			<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
			<input bind:value={q} placeholder="Find someone" spellcheck="false" />
		</label>
		<div class="pop lang">
			<button class="fbtn" class:on={langs.length} onclick={() => (langOpen = !langOpen)} aria-expanded={langOpen}>
				{#if langs.length}<span class="dots">{#each langs as l}<i style="background:{langColor(l)}"></i>{/each}</span>{langs.length === 1 ? langs[0] : `${langs.length} languages`}{:else}Language{/if}
				<svg width="10" height="10" viewBox="0 0 10 10"><path d="M2 3.5 5 6.5 8 3.5" stroke="currentColor" fill="none" stroke-width="1.4" stroke-linecap="round" /></svg>
			</button>
			{#if langOpen}
				<div class="menu" transition:fly={{ y: -6, duration: 180 }}>
					{#each topLangs as l}
						<button class="mi" class:on={langs.includes(l)} onclick={() => toggleLang(l)}><i style="background:{langColor(l)}"></i>{l}<span class="check">✓</span></button>
					{/each}
					{#if langs.length}<button class="mi clear" onclick={() => ((langs = []), (langOpen = false))}>Clear</button>{/if}
				</div>
			{/if}
		</div>
		{#if by === 'score'}
			<div class="recipe" transition:fade={{ duration: 200 }}>
				{#each RECIPES as r}
					<button class="rc" class:on={recipeId === r.id} onclick={() => pickRecipe(r.id)} title={r.blurb}>{r.label}</button>
				{/each}
				{#if recipeId === 'custom'}<span class="rc on custom" in:fade>Custom</span>{/if}
			</div>
			<div class="pop rpick" transition:fade={{ duration: 200 }}>
				<button class="fbtn" onclick={() => (recipeOpen = !recipeOpen)} aria-expanded={recipeOpen}>
					<span class="rl">Recipe</span>{recipeId === 'custom' ? 'Custom' : RECIPES.find((r) => r.id === recipeId)?.label}
					<svg width="10" height="10" viewBox="0 0 10 10"><path d="M2 3.5 5 6.5 8 3.5" stroke="currentColor" fill="none" stroke-width="1.4" stroke-linecap="round" /></svg>
				</button>
				{#if recipeOpen}
					<div class="menu" transition:fly={{ y: -6, duration: 180 }}>
						{#each RECIPES as r}
							<button class="mi" class:on={recipeId === r.id} onclick={() => pickRecipe(r.id)}><span class="mt">{r.label}<em>{r.blurb}</em></span><span class="check">✓</span></button>
						{/each}
					</div>
				{/if}
			</div>
			<button class="tune" class:on={tuning} onclick={() => (tuning = !tuning)} aria-label="Tune the score" transition:fade={{ duration: 200 }}>
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M20 18h0" /><circle cx="16" cy="6" r="2" /><circle cx="10" cy="12" r="2" /><circle cx="18" cy="18" r="2" /></svg>
				<span class="tl">Tune</span>
			</button>
		{/if}
		<span class="ranked num">{ranked.length} ranked</span>
	<button class="toggle" class:on={hideFarms} onclick={() => (hideFarms = !hideFarms)} title="Hide accounts with 90%+ of their commits in one starless repository">
			<span class="sw"><span></span></span>
			<span class="long">Hide single-repo farms</span><span class="short">Hide farms</span> <span class="count num">{farms}</span>
		</button>
	</div>

	{#if by === 'score'}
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
	<div class="list" role="list">
		{#each visible as u, i (u.login)}
			<div id="u-{u.login}" animate:flip={{ duration: 650, easing: quintOut }}>
				<Row {u} {by} {max} index={i} open={openLogin === u.login} ranks={ranksBy.get(u.login) ?? {}} days={days?.[u.login] ?? null} ontoggle={() => toggle(u.login)} />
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
	<p class="stamp">Updated <time datetime={loc.generated}>{updated}</time> · rolling 12 months · data from GitHub's public API</p>
</section>

<section class="wrap about-loc" aria-labelledby="about-h">
	<h2 id="about-h">About the {loc.name} GitHub rankings</h2>
	<div class="cols">
		<div class="prose">
			<p>
				{#if loc.kind === 'world'}
					These rankings pool all {full(loc.cohort)} developers ranked in any of our countries and cities, each counted once.
				{:else}
					These rankings cover the {full(loc.cohort)} most-followed GitHub users who list {loc.name} as their location (at least {loc.minFollowers} followers).
				{/if}
				Over the last 12 months the top {loc.users.length} made <strong>{full(totals.commits)}</strong> public commits, merged
				<strong>{full(totals.merged)}</strong> pull requests and gave <strong>{full(totals.reviews)}</strong> code reviews across
				<strong>{full(totals.repos)}</strong> repositories.
			</p>
			<p>
				{#each bestBy as { k, u }, i}{#if i > 0}{i === bestBy.length - 1 ? ' and ' : ', '}{/if}<a href={profilePath(u.login)}>{u.name ?? u.login}</a> leads on
					<a href={locationPath(loc.slug, k)}>{metric(k).label.toLowerCase()}</a> ({fmt(u[k] as number)}){/each}.
				The most common languages here are {langCounts.map(([l]) => l).join(', ')}.
			</p>
			<p>
				Unlike committers.top, nobody is removed for being too active: every developer is ranked on every metric, and the overall score blends them so no single
				number decides. <a href="/about">How the score works</a>.
			</p>
		</div>
		<nav class="links" aria-label="More rankings">
			<h3>Rankings in {loc.name}</h3>
			<ul>
				{#each [...PRIMARY, ...MORE] as k}<li><a href={locationPath(loc.slug, k)} aria-current={k === data.by ? 'page' : undefined}>{headline(k, loc.name)}</a></li>{/each}
			</ul>
			{#if parentLoc || children.length || siblings.length}
				<h3>Nearby</h3>
				<ul class="places">
					{#if parentLoc}<li><a href={locationPath(parentLoc.slug)}>{parentLoc.flag} {parentLoc.name}</a></li>{/if}
					{#each children as l}<li><a href={locationPath(l.slug)}>{l.flag} {l.name}</a></li>{/each}
					{#each siblings as l}<li><a href={locationPath(l.slug)}>{l.flag} {l.name}</a></li>{/each}
				</ul>
			{/if}
		</nav>
	</div>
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
	.crumbs {
		display: inline-flex;
		align-items: center;
		gap: 6px;
	}
	.crumbs a {
		color: var(--muted);
		transition: color 200ms;
	}
	.crumbs a:hover {
		color: var(--accent);
	}
	.crumbs span {
		color: var(--dim);
	}
	h1 .pre {
		display: block;
		font-size: clamp(14px, 1.3vw, 16px);
		font-weight: 500;
		letter-spacing: -0.005em;
		line-height: 1.3;
		margin-bottom: 4px;
		color: var(--muted);
		-webkit-text-fill-color: var(--muted);
	}
	h1 .name {
		display: block;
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
		margin-top: 16px;
		padding: 10px 0;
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
	.tabs > .tab,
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
	.tabs > .tab i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--h);
		opacity: 0.5;
		transition: opacity 250ms, box-shadow 250ms;
	}
	.tabs > .tab:hover,
	.more > button:hover {
		color: var(--text);
	}
	.tabs > .tab[data-active='true'],
	.more > button[data-active='true'] {
		color: var(--text);
	}
	.tabs > .tab[data-active='true'] i {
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
	.menu a {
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
	.menu a:hover,
	.menu a.on {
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
		gap: 8px;
		padding: 0 0 12px;
	}
	.ranked {
		margin-left: auto;
		padding-right: 6px;
		color: var(--dim);
		font-size: 12.5px;
		white-space: nowrap;
	}
	.pop {
		position: relative;
		flex: none;
	}
	.fbtn {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		height: 32px;
		padding: 0 11px;
		border-radius: 10px;
		border: 1px solid var(--line);
		background: var(--panel);
		font-size: 12.5px;
		color: var(--muted);
		white-space: nowrap;
		transition: color 200ms, border-color 200ms;
	}
	.fbtn:hover,
	.fbtn[aria-expanded='true'],
	.fbtn.on {
		color: var(--text);
		border-color: var(--line-2);
	}
	.fbtn .dots {
		display: inline-flex;
	}
	.fbtn .dots i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		margin-right: -2px;
		box-shadow: 0 0 0 1.5px var(--bg);
	}
	.fbtn .rl {
		color: var(--dim);
	}
	.mi {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px;
		border-radius: 8px;
		font-size: 13px;
		color: var(--muted);
		text-align: left;
		white-space: nowrap;
	}
	.mi:hover {
		background: var(--panel-2);
		color: var(--text);
	}
	.mi.on {
		color: var(--text);
	}
	.mi .check {
		margin-left: auto;
		padding-left: 12px;
		color: var(--accent);
		opacity: 0;
	}
	.mi.on .check {
		opacity: 1;
	}
	.mi .mt {
		display: flex;
		flex-direction: column;
	}
	.mi .mt em {
		font-style: normal;
		font-size: 11.5px;
		color: var(--dim);
	}
	.mi.clear {
		justify-content: center;
		margin-top: 4px;
		border-top: 1px solid var(--line);
		border-radius: 0 0 8px 8px;
		color: var(--dim);
	}
	.rpick {
		display: none;
	}
	.toggle .short {
		display: none;
	}
	.search {
		flex: 0 1 220px;
		min-width: 0;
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
		width: 100%;
		min-width: 0;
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
		flex: none;
		white-space: nowrap;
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
		gap: 2px;
		padding: 2px;
		border-radius: 10px;
		border: 1px solid var(--line);
		flex: none;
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
		flex: none;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		height: 32px;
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
		padding-bottom: 14px;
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
		margin-top: 12px;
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
	.about-loc {
		margin-top: 72px;
		padding-top: 40px;
		border-top: 1px solid var(--line);
	}
	.about-loc h2 {
		margin: 0 0 20px;
		font-size: 20px;
		letter-spacing: -0.02em;
		font-weight: 600;
	}
	.cols {
		display: grid;
		grid-template-columns: minmax(0, 1.6fr) minmax(0, 1fr);
		gap: 48px;
	}
	.prose p {
		margin: 0 0 14px;
		color: var(--muted);
		line-height: 1.75;
		font-size: 14.5px;
	}
	.prose strong {
		color: var(--text);
		font-weight: 600;
	}
	.about-loc a {
		color: var(--text);
		text-decoration: underline;
		text-decoration-color: color-mix(in oklab, var(--accent) 50%, transparent);
		text-underline-offset: 3px;
		transition: color 200ms;
	}
	.about-loc a:hover {
		color: var(--accent);
	}
	.links h3 {
		margin: 0 0 10px;
		font-size: 11px;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--dim);
		font-weight: 500;
	}
	.links ul {
		list-style: none;
		margin: 0 0 24px;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 13.5px;
	}
	.links ul.places {
		flex-direction: row;
		flex-wrap: wrap;
		gap: 6px 14px;
	}
	.links a[aria-current='page'] {
		color: var(--accent);
		text-decoration: none;
	}
	@media (max-width: 820px) {
		.cols {
			grid-template-columns: 1fr;
		}
	}
	.stamp {
		text-align: center;
		color: var(--dim);
		font-size: 12px;
		margin-top: 36px;
	}
	@media (max-width: 1100px) {
		.recipe {
			display: none;
		}
		.rpick {
			display: block;
		}
		.toggle .long {
			display: none;
		}
		.toggle .short {
			display: inline;
		}
	}
	@media (max-width: 900px) {
		.hero {
			padding: 20px 0 16px;
		}
		.inner {
			grid-template-columns: 1fr;
			gap: 14px;
		}
		.kpis {
			grid-template-columns: repeat(4, auto);
			justify-content: space-between;
			gap: 4px 16px;
			padding-bottom: 0;
		}
		.kpis .v {
			font-size: 20px;
		}
		.kpis .k {
			font-size: 10.5px;
			letter-spacing: 0.04em;
		}
		h1 {
			margin: 8px 0 6px;
		}
	}
	@media (max-width: 640px) {
		.hero {
			padding: 14px 0 12px;
		}
		.cohort,
		.dot,
		.lede {
			display: none;
		}
		h1 {
			font-size: 40px;
			margin-bottom: 0;
		}
		.inner {
			gap: 12px;
		}
		.kpis .v {
			font-size: 17px;
		}
		.kpis .k {
			text-transform: none;
			letter-spacing: 0;
			font-size: 11px;
		}
		.controls {
			position: relative;
			top: auto;
			margin-top: 12px;
		}
		.tabs > .tab,
		.more > button {
			padding: 0 11px;
		}
		.tabs {
			mask-image: linear-gradient(90deg, black 82%, transparent);
		}
		.filters {
			flex-wrap: wrap;
		}
		.search {
			flex: 1 1 0;
			order: 0;
		}
		.toggle {
			order: 1;
		}
		.ranked {
			display: none;
		}
		.pop.lang,
		.pop.rpick,
		.tune {
			order: 2;
		}
		.filters::after {
			content: '';
			order: 1;
			flex-basis: 100%;
		}
		.tune .tl,
		.toggle .count,
		.hint {
			display: none;
		}
		.head {
			justify-content: flex-end;
			padding: 4px 4px 8px;
		}
	}
</style>
