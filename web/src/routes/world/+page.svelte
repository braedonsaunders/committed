<script lang="ts">
	import { onMount, tick } from 'svelte';
	import { fly, fade } from 'svelte/transition';
	import { quintOut } from 'svelte/easing';
	import { replaceState } from '$app/navigation';
	import Globe from '#lib/Globe.svelte';
	import type { Arc } from '#lib/Globe.svelte';
	import Counter from '#lib/Counter.svelte';
	import Seo from '#lib/Seo.svelte';
	import { locationPath } from '#lib/data';

	let { data } = $props();
	const W = $derived(data.world);
	const C = $derived(W.countries);

	type Repo = { name: string; stars: number; cs: [number, number, number][] };
	type Sel = { kind: 'country'; ci: number } | { kind: 'repo'; repo: Repo } | null;
	let sel = $state<Sel>(null);
	let hovered = $state(-1);
	let zoom = $state(1);
	let focus = $state<{ lat: number; lon: number; at: number } | null>(null);
	let wide = $state(true);

	const repos: Repo[] = $derived(W.repos);
	const links = $derived(W.pairs.map(([a, b, w, via]) => ({ a, b, w, via: via.map(([ri]) => repos[ri]).filter(Boolean) })));
	const degree = $derived.by(() => {
		const d = C.map(() => 0);
		for (const l of links) (d[l.a]++, d[l.b]++);
		return d;
	});

	// ---------- what the globe shows ----------
	const view = $derived.by((): { arcs: Arc[]; lit: Set<number> | null; labels: number[]; pulse: number[] } => {
		if (sel?.kind === 'country') {
			const ci = sel.ci;
			const mine = links.filter((l) => l.a === ci || l.b === ci);
			const partners = mine.map((l) => (l.a === ci ? l.b : l.a));
			return { arcs: mine, lit: new Set([ci, ...partners]), labels: [ci, ...partners], pulse: [ci] };
		}
		if (sel?.kind === 'repo') {
			const cs = sel.repo.cs;
			const [hub, hw] = cs[0];
			return {
				arcs: cs.slice(1).map(([ci, w]) => ({ a: hub, b: ci, w: Math.min(w, hw) })),
				lit: new Set(cs.map(([ci]) => ci)),
				labels: cs.map(([ci]) => ci),
				pulse: [hub]
			};
		}
		return { arcs: links.slice(0, 150), lit: null, labels: [], pulse: [] };
	});

	function selectCountry(ci: number, fly = true) {
		if (ci < 0) return clear();
		sel = { kind: 'country', ci };
		if (fly) focus = { lat: C[ci].lat, lon: C[ci].lon, at: Date.now() };
		sync();
	}
	function selectRepo(repo: Repo) {
		sel = { kind: 'repo', repo };
		const hub = repo.cs[0][0];
		focus = { lat: C[hub].lat, lon: C[hub].lon, at: Date.now() };
		sync();
	}
	function clear() {
		sel = null;
		sync();
	}
	function sync() {
		const u = new URL(location.href);
		u.searchParams.delete('c');
		u.searchParams.delete('repo');
		if (sel?.kind === 'country') u.searchParams.set('c', C[sel.ci].slug);
		if (sel?.kind === 'repo') u.searchParams.set('repo', sel.repo.name);
		replaceState(u, {});
	}

	// ---------- search: every repo and country ----------
	let q = $state('');
	let searchOpen = $state(false);
	let active = $state(0);
	let input = $state<HTMLInputElement>();
	let extra = $state<Repo[]>([]);
	let extraLoading: Promise<void> | null = null;
	function loadExtra() {
		extraLoading ??= fetch('/data/world-search.json')
			.then((r) => r.json())
			.then((rows: [string, number, [number, number, number][]][]) => {
				extra = rows.map(([name, stars, cs]) => ({ name, stars, cs }));
			})
			.catch(() => {});
		return extraLoading;
	}
	type Hit = { kind: 'country'; ci: number } | { kind: 'repo'; repo: Repo };
	const hits = $derived.by((): Hit[] => {
		const s = q.trim().toLowerCase();
		if (!s) return [];
		// a country leads only when a word of its name starts with the query ("ether" is a repo, not the Netherlands)
		const wordStart = (n: string) => n.toLowerCase().split(/[\s-]+/).some((w) => w.startsWith(s)) || n.toLowerCase().startsWith(s);
		const matching = C.map((c, ci) => ({ c, ci }))
			.filter(({ c }) => c.name.toLowerCase().includes(s))
			.sort((a, b) => +!wordStart(a.c.name) - +!wordStart(b.c.name) || b.c.commits - a.c.commits);
		const toHit = ({ ci }: { ci: number }) => ({ kind: 'country' as const, ci });
		const countries = matching.filter(({ c }) => wordStart(c.name)).slice(0, 3).map(toHit);
		const inner = matching.filter(({ c }) => !wordStart(c.name)).slice(0, 2).map(toHit);
		const rank = (r: Repo) => {
			const n = r.name.toLowerCase(), base = n.split('/')[1] ?? n;
			return n === s || base === s ? 0 : base.startsWith(s) ? 1 : n.startsWith(s) ? 2 : n.includes(s) ? 3 : 9;
		};
		const found: { r: Repo; k: number }[] = [];
		for (const r of repos) {
			const k = rank(r);
			if (k < 9) found.push({ r, k });
		}
		for (const r of extra) {
			const k = rank(r);
			if (k < 9) found.push({ r, k });
		}
		found.sort((a, b) => a.k - b.k || b.r.cs.length - a.r.cs.length || b.r.stars - a.r.stars);
		return [...countries, ...found.slice(0, 8).map(({ r }) => ({ kind: 'repo' as const, repo: r })), ...inner];
	});
	$effect(() => {
		void q;
		active = 0;
	});
	function choose(h: Hit) {
		if (h.kind === 'country') selectCountry(h.ci);
		else selectRepo(h.repo);
		q = '';
		searchOpen = false;
		input?.blur();
	}
	function keys(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') (e.preventDefault(), (active = Math.min(hits.length - 1, active + 1)));
		else if (e.key === 'ArrowUp') (e.preventDefault(), (active = Math.max(0, active - 1)));
		else if (e.key === 'Enter' && hits[active]) choose(hits[active]);
		else if (e.key === 'Escape') ((q = ''), input?.blur());
	}
	function globalKeys(e: KeyboardEvent) {
		const t = e.target as HTMLElement;
		if (e.key === '/' && !['INPUT', 'TEXTAREA'].includes(t.tagName)) (e.preventDefault(), input?.focus());
		else if (e.key === 'Escape' && !q && sel) clear();
	}

	// ---------- panel content ----------
	const partners = $derived.by(() => {
		if (sel?.kind !== 'country') return [];
		const ci = sel.ci;
		return links
			.filter((l) => l.a === ci || l.b === ci)
			.slice(0, 8)
			.map((l) => ({ ci: l.a === ci ? l.b : l.a, w: l.w, via: l.via }));
	});
	const projects = $derived.by(() => {
		if (sel?.kind !== 'country') return [];
		const ci = sel.ci;
		return repos
			.map((r) => ({ r, mine: r.cs.find(([c]) => c === ci) }))
			.filter((x) => x.mine)
			.sort((a, b) => b.mine![1] - a.mine![1])
			.slice(0, 6)
			.map((x) => x.r);
	});
	// repos built by the most of the same countries
	const related = $derived.by(() => {
		if (sel?.kind !== 'repo') return [];
		const me = sel.repo, mine = new Set(me.cs.map(([ci]) => ci));
		if (me.cs.length === 1) {
			const ci = me.cs[0][0];
			return repos
				.map((r) => ({ r, w: r.cs.find(([c]) => c === ci)?.[1] ?? 0 }))
				.filter((x) => x.w > 0)
				.sort((a, b) => b.w - a.w)
				.slice(0, 8)
				.map((x) => x.r);
		}
		return repos
			.filter((r) => r.name !== me.name)
			.map((r) => ({ r, k: r.cs.reduce((n, [ci]) => n + +mine.has(ci), 0) / Math.sqrt(r.cs.length) }))
			.filter((x) => x.k > 0)
			.sort((a, b) => b.k - a.k || b.r.stars - a.r.stars)
			.slice(0, 8)
			.map((x) => x.r);
	});
	const constellations = $derived(repos.slice(0, 12));
	const strongest = $derived(links.slice(0, 5));
	const mostConnected = $derived(
		C.map((c, ci) => ({ c, ci, d: degree[ci] }))
			.sort((a, b) => b.d - a.d)
			.slice(0, 8)
	);
	const repoTotals = (r: Repo) => ({ commits: r.cs.reduce((s, x) => s + x[1], 0), devs: r.cs.reduce((s, x) => s + (x[2] ?? 0), 0) });

	const nf = (n: number) => (n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1e4 ? Math.round(n / 1e3) + 'k' : n.toLocaleString('en-US'));
	const owner = (name: string) => name.split('/')[0];
	const short = (name: string) => name.split('/')[1] ?? name;
	const avatar = (name: string, size = 40) => `https://github.com/${owner(name)}.png?size=${size}`;

	onMount(() => {
		const mq = matchMedia('(min-width: 1000px)');
		const set = () => (wide = mq.matches);
		set();
		mq.addEventListener('change', set);
		// deep links: /world?c=france or /world?repo=rust-lang/rust
		const params = new URLSearchParams(location.search);
		const c = params.get('c'), r = params.get('repo');
		if (c) {
			const ci = C.findIndex((x) => x.slug === c);
			if (ci >= 0) tick().then(() => selectCountry(ci));
		} else if (r) {
			const found = repos.find((x) => x.name.toLowerCase() === r.toLowerCase());
			if (found) tick().then(() => selectRepo(found));
			else loadExtra().then(() => {
				const x = extra.find((x) => x.name.toLowerCase() === r.toLowerCase());
				if (x) selectRepo(x);
			});
		}
		return () => mq.removeEventListener('change', set);
	});
</script>

<svelte:window onkeydown={globalKeys} />

<Seo
	title="The world ships together: countries linked by the GitHub repos they build | committed"
	description="An interactive globe of {W.totals.links.toLocaleString('en-US')} links between {W.totals.countries} countries whose developers commit to the same open-source repositories. Search any project."
	path="/world"
	noindex
/>

<section class="world">
	<div class="stage">
		<Globe
			countries={C}
			dots={W.dots}
			arcs={view.arcs}
			lit={view.lit}
			labels={view.labels}
			pulse={view.pulse}
			spin={!sel}
			offsetX={wide ? -170 : 0}
			offsetY={wide ? 36 : 0}
			{focus}
			bind:hovered
			bind:zoom
			onpick={(ci) => (ci < 0 ? clear() : selectCountry(ci, true))}
		/>
	</div>

	<header class="top" in:fly={{ y: 12, duration: 900, easing: quintOut }}>
		<h1>The world ships together.</h1>
		<p class="stats num">
			<span><Counter value={W.totals.links} duration={1600} /> links</span><i></i>
			<span><Counter value={W.totals.countries} duration={1600} /> countries</span><i></i>
			<span><Counter value={W.totals.repos} duration={1600} /> shared repos</span>
		</p>
		<div class="search" class:open={searchOpen && hits.length}>
			<svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
			<input
				bind:this={input}
				bind:value={q}
				onfocus={() => ((searchOpen = true), loadExtra())}
				onblur={() => setTimeout(() => (searchOpen = false), 150)}
				onkeydown={keys}
				placeholder="Search any repo or country"
				spellcheck="false"
				autocomplete="off"
				aria-label="Search repositories and countries"
			/>
			<kbd>/</kbd>
			{#if searchOpen && q.trim()}
				<div class="results" transition:fly={{ y: -6, duration: 160 }}>
					{#each hits as h, i}
						<button class="hit" class:on={i === active} onmouseenter={() => (active = i)} onmousedown={(e) => (e.preventDefault(), choose(h))}>
							{#if h.kind === 'country'}
								<span class="ic flag">{C[h.ci].flag}</span>
								<span class="t"><strong>{C[h.ci].name}</strong><em>{nf(C[h.ci].devs)} developers · {degree[h.ci]} links</em></span>
							{:else}
								<img class="ic" src={avatar(h.repo.name)} alt="" width="24" height="24" loading="lazy" />
								<span class="t"><strong><span class="o">{owner(h.repo.name)}/</span>{short(h.repo.name)}</strong><em>{h.repo.cs.length === 1 ? `${C[h.repo.cs[0][0]].flag} ${C[h.repo.cs[0][0]].name}` : `${h.repo.cs.length} countries`}{#if h.repo.stars}&nbsp;· ★ {nf(h.repo.stars)}{/if}</em></span>
							{/if}
						</button>
					{:else}
						<p class="none">{extraLoading && !extra.length ? 'Searching…' : 'No ranked developer has it in their top repos yet.'}</p>
					{/each}
				</div>
			{/if}
		</div>
	</header>

	<aside class="panel">
		{#key sel ? (sel.kind === 'country' ? 'c' + sel.ci : 'r' + sel.repo.name) : 'none'}
			<div class="inner" in:fly={{ y: 10, duration: 420, easing: quintOut }}>
				{#if sel?.kind === 'country'}
					{@const c = C[sel.ci]}
					<button class="back" onclick={clear}>← The world</button>
					<h2 class="title"><span class="flag">{c.flag}</span>{c.name}</h2>
					<div class="kpis">
						<div><b class="num">{nf(c.devs)}</b><span>developers</span></div>
						<div><b class="num">{nf(c.commits)}</b><span>commits</span></div>
						<div><b class="num">{degree[sel.ci]}</b><span>links</span></div>
					</div>
					<h3>Builds most with</h3>
					{#if partners.length}
						<ul class="rows">
							{#each partners as p, i}
								<li style="--d:{i * 40}ms">
									<div class="row" role="button" tabindex="0" onclick={() => selectCountry(p.ci)} onkeydown={(e) => e.key === 'Enter' && selectCountry(p.ci)} onmouseenter={() => (hovered = p.ci)} onmouseleave={() => (hovered = -1)}>
										<span class="who">{C[p.ci].flag} {C[p.ci].name}</span>
										<span class="via">
											{#each p.via.slice(0, 3) as r}<button class="rlink" onclick={(e) => (e.stopPropagation(), selectRepo(r))}>{short(r.name)}</button>{/each}
										</span>
									</div>
								</li>
							{/each}
						</ul>
					{:else}
						<p class="muted">No shared repositories with other ranked countries yet.</p>
					{/if}
					{#if projects.length}
						<h3>Its biggest shared projects</h3>
						<div class="chips">
							{#each projects as r}
								<button class="chip" onclick={() => selectRepo(r)}><img src={avatar(r.name, 32)} alt="" width="16" height="16" loading="lazy" />{short(r.name)}<span class="num">{r.cs.length}</span></button>
							{/each}
						</div>
					{/if}
					<a class="cta" href={locationPath(c.slug)}>Open the {c.name} leaderboard →</a>
				{:else if sel?.kind === 'repo'}
					{@const r = sel.repo}
					{@const t = repoTotals(r)}
					{@const top = r.cs[0][1]}
					<button class="back" onclick={clear}>← The world</button>
					<div class="repohead">
						<img src={avatar(r.name, 80)} alt="" width="44" height="44" />
						<div>
							<span class="o">{owner(r.name)}</span>
							<h2 class="title repo"><a href="https://github.com/{r.name}" target="_blank" rel="noopener">{short(r.name)}</a></h2>
						</div>
					</div>
					<div class="kpis">
						<div><b class="num">{r.cs.length}</b><span>{r.cs.length === 1 ? 'country' : 'countries'}</span></div>
						<div><b class="num">{nf(t.devs)}</b><span>ranked devs</span></div>
						<div><b class="num">{nf(t.commits)}</b><span>commits</span></div>
						{#if r.stars}<div><b class="num">★ {nf(r.stars)}</b><span>stars</span></div>{/if}
					</div>
					{#if r.cs.length === 1}<p class="muted">Only ranked developers in {C[r.cs[0][0]].name} have it among their top repositories so far.</p>{/if}
					<ul class="bars">
						{#each r.cs.slice(0, 20) as [ci, w, devs], i}
							<li style="--d:{i * 35}ms">
								<button class="bar" onclick={() => selectCountry(ci)} onmouseenter={() => (hovered = ci)} onmouseleave={() => (hovered = -1)}>
									<span class="who">{C[ci].flag} {C[ci].name}</span>
									<span class="n num">{nf(w)}<em>{devs} dev{devs === 1 ? '' : 's'}</em></span>
									<i style="width:{Math.max(3, (w / top) * 100)}%"></i>
								</button>
							</li>
						{/each}
					</ul>
					{#if related.length}
						<h3>{r.cs.length === 1 ? `Shared projects from ${C[r.cs[0][0]].name}` : 'Built by the same countries'}</h3>
						<div class="chips">
							{#each related as x}
								<button class="chip" onclick={() => selectRepo(x)} title={x.name}><img src={avatar(x.name, 32)} alt="" width="16" height="16" loading="lazy" />{short(x.name)}<span class="num">{x.cs.length}</span></button>
							{/each}
						</div>
					{/if}
					<a class="cta" href="https://github.com/{r.name}" target="_blank" rel="noopener">Open {r.name} on GitHub →</a>
				{:else}
					<h3>Constellations</h3>
					<div class="chips">
						{#each constellations as r}
							<button class="chip" onclick={() => selectRepo(r)} title={r.name}><img src={avatar(r.name, 32)} alt="" width="16" height="16" loading="lazy" />{short(r.name)}<span class="num">{r.cs.length}</span></button>
						{/each}
					</div>
					<h3>Strongest links</h3>
					<ul class="rows">
						{#each strongest as l, i}
							<li style="--d:{i * 40}ms">
								<div class="row" role="button" tabindex="0" onclick={() => selectCountry(l.a)} onkeydown={(e) => e.key === 'Enter' && selectCountry(l.a)}>
									<span class="who">{C[l.a].flag} {C[l.a].name} <em>⟷</em> {C[l.b].flag} {C[l.b].name}</span>
									<span class="via">
										{#each l.via.slice(0, 3) as r}<button class="rlink" onclick={(e) => (e.stopPropagation(), selectRepo(r))}>{short(r.name)}</button>{/each}
									</span>
								</div>
							</li>
						{/each}
					</ul>
					<h3>Most connected</h3>
					<div class="chips">
						{#each mostConnected as m}
							<button class="chip" onclick={() => selectCountry(m.ci)}>{m.c.flag} {m.c.name}<span class="num">{m.d}</span></button>
						{/each}
					</div>
				{/if}
			</div>
		{/key}
	</aside>

	<div class="legend" in:fade={{ delay: 900, duration: 600 }}>
		<span>Fewer</span>
		{#each ['#c9eedb', '#94dfba', '#4fca8f', '#16a96b', '#0b7a4c'] as c}<i style="background:{c}"></i>{/each}
		<span>More commits</span>
	</div>
	<div class="zoom" in:fade={{ delay: 900, duration: 600 }}>
		<button onclick={() => (zoom = Math.min(3.2, zoom * 1.3))} aria-label="Zoom in">+</button>
		<button onclick={() => (zoom = Math.max(0.8, zoom / 1.3))} aria-label="Zoom out">−</button>
		{#if zoom !== 1}<button class="reset" onclick={() => (zoom = 1)} aria-label="Reset zoom" transition:fade={{ duration: 150 }}>1×</button>{/if}
	</div>
</section>

<style>
	.world {
		position: relative;
		height: calc(100vh - 64px);
		min-height: 640px;
		overflow: hidden;
		background: radial-gradient(1200px 700px at 38% 52%, rgba(16, 185, 129, 0.05), transparent 70%);
	}
	.stage {
		position: absolute;
		inset: 0;
	}
	.top {
		position: absolute;
		top: 28px;
		left: max(32px, calc((100vw - 1440px) / 2 + 32px));
		z-index: 5;
		width: min(420px, calc(100% - 64px));
		pointer-events: none;
	}
	.top::before {
		content: '';
		position: absolute;
		inset: -60px -90px -50px -60px;
		z-index: -1;
		background: radial-gradient(closest-side, var(--bg) 55%, color-mix(in oklab, var(--bg) 0%, transparent));
		pointer-events: none;
	}
	.top > * {
		pointer-events: auto;
	}
	h1 {
		margin: 0;
		font-size: clamp(30px, 3.2vw, 46px);
		font-weight: 650;
		letter-spacing: -0.05em;
		line-height: 1;
		background: linear-gradient(180deg, #0b0c0f 40%, color-mix(in oklab, var(--accent) 75%, #0b0c0f) 160%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		pointer-events: none;
	}
	.stats {
		display: flex;
		align-items: center;
		gap: 10px;
		margin: 10px 0 16px;
		color: var(--muted);
		font-size: 13px;
		pointer-events: none;
	}
	.stats i {
		width: 3px;
		height: 3px;
		border-radius: 50%;
		background: var(--dim);
	}
	.search {
		position: relative;
		display: flex;
		align-items: center;
		gap: 10px;
		height: 46px;
		padding: 0 12px 0 16px;
		border-radius: 14px;
		background: rgba(255, 255, 255, 0.86);
		border: 1px solid var(--line);
		box-shadow: 0 1px 2px rgba(15, 20, 30, 0.04), 0 14px 40px -18px rgba(15, 20, 30, 0.25);
		backdrop-filter: blur(16px);
		color: var(--dim);
		transition: border-color 200ms, box-shadow 200ms;
	}
	.search:focus-within {
		border-color: color-mix(in oklab, var(--accent) 50%, transparent);
		box-shadow: 0 0 0 4px color-mix(in oklab, var(--accent) 12%, transparent), 0 14px 40px -18px rgba(15, 20, 30, 0.25);
	}
	.search input {
		flex: 1;
		min-width: 0;
		border: 0;
		outline: 0;
		background: none;
		font-size: 15px;
		color: var(--text);
	}
	.search input::placeholder {
		color: var(--dim);
	}
	kbd {
		font: inherit;
		font-size: 11px;
		padding: 2px 7px;
		border-radius: 6px;
		border: 1px solid var(--line);
		color: var(--dim);
	}
	.results {
		position: absolute;
		top: calc(100% + 8px);
		left: 0;
		right: 0;
		max-height: 420px;
		overflow-y: auto;
		padding: 6px;
		border-radius: 14px;
		background: rgba(255, 255, 255, 0.97);
		border: 1px solid var(--line-2);
		box-shadow: 0 24px 60px -16px rgba(15, 20, 30, 0.25);
	}
	.hit {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 10px;
		border-radius: 10px;
		text-align: left;
	}
	.hit.on {
		background: var(--panel-2);
	}
	.ic {
		width: 24px;
		height: 24px;
		border-radius: 7px;
		flex: none;
		display: grid;
		place-items: center;
		background: var(--panel);
	}
	.ic.flag {
		font-size: 18px;
		background: none;
	}
	.t {
		display: flex;
		flex-direction: column;
		min-width: 0;
	}
	.t strong {
		font-size: 13.5px;
		font-weight: 550;
		color: var(--text);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.t .o {
		color: var(--dim);
		font-weight: 450;
	}
	.t em {
		font-style: normal;
		font-size: 12px;
		color: var(--dim);
	}
	.none {
		margin: 0;
		padding: 14px;
		color: var(--dim);
		font-size: 13px;
		text-align: center;
	}

	.panel {
		position: absolute;
		z-index: 5;
		top: 24px;
		bottom: 24px;
		right: max(24px, calc((100vw - 1440px) / 2 + 24px));
		width: 360px;
		overflow-y: auto;
		scrollbar-width: none;
		padding: 22px;
		border-radius: 20px;
		background: rgba(255, 255, 255, 0.78);
		border: 1px solid var(--line);
		box-shadow: 0 1px 2px rgba(15, 20, 30, 0.04), 0 24px 60px -28px rgba(15, 20, 30, 0.25);
		backdrop-filter: blur(18px) saturate(1.3);
	}
	h3 {
		font-size: 11px;
		text-transform: uppercase;
		letter-spacing: 0.1em;
		color: var(--dim);
		font-weight: 500;
		margin: 24px 0 10px;
	}
	.inner > h3:first-child {
		margin-top: 2px;
	}
	.muted {
		color: var(--dim);
		font-size: 12.5px;
		line-height: 1.5;
		margin: 12px 0 0;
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
		padding: 0 11px 0 8px;
		border-radius: 999px;
		border: 1px solid var(--line);
		background: var(--surface);
		font-size: 12.5px;
		color: var(--text);
		transition: border-color 200ms, transform 250ms var(--spring);
	}
	.chip img {
		border-radius: 5px;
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
		display: flex;
		flex-direction: column;
		gap: 3px;
		padding: 8px 10px;
		border-radius: 10px;
		cursor: pointer;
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
		display: flex;
		flex-wrap: wrap;
		gap: 4px 10px;
	}
	.rlink {
		font-size: 12px;
		color: var(--dim);
		transition: color 150ms;
	}
	.rlink:hover {
		color: var(--accent);
		text-decoration: underline;
	}
	.back {
		font-size: 12.5px;
		color: var(--dim);
		margin-bottom: 12px;
	}
	.back:hover {
		color: var(--text);
	}
	.title {
		margin: 0;
		font-size: 28px;
		font-weight: 650;
		letter-spacing: -0.04em;
		display: flex;
		align-items: center;
		gap: 10px;
		line-height: 1.1;
	}
	.title.repo {
		font-size: 22px;
		word-break: break-word;
	}
	.title a {
		color: var(--text);
	}
	.title a:hover {
		color: var(--accent);
	}
	.flag {
		font-size: 28px;
	}
	.repohead {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.repohead img {
		border-radius: 12px;
		border: 1px solid var(--line);
	}
	.repohead .o {
		font-size: 12.5px;
		color: var(--dim);
	}
	.kpis {
		display: flex;
		gap: 22px;
		margin-top: 16px;
		padding-bottom: 4px;
	}
	.kpis div {
		display: flex;
		flex-direction: column;
	}
	.kpis b {
		font-size: 19px;
		font-weight: 600;
		letter-spacing: -0.03em;
	}
	.kpis span {
		font-size: 11px;
		color: var(--dim);
	}
	.bars {
		margin-top: 16px;
	}
	.bar {
		position: relative;
		width: 100%;
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 8px 10px 13px;
		border-radius: 10px;
		text-align: left;
	}
	.bar .n {
		font-size: 12.5px;
		color: var(--muted);
		display: flex;
		gap: 8px;
		align-items: baseline;
	}
	.bar .n em {
		font-style: normal;
		font-size: 11.5px;
		color: var(--dim);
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
		margin-top: 20px;
		font-size: 13px;
		font-weight: 550;
		color: var(--accent);
	}
	.legend {
		position: absolute;
		z-index: 4;
		left: max(32px, calc((100vw - 1440px) / 2 + 32px));
		bottom: 28px;
		display: flex;
		align-items: center;
		gap: 4px;
		font-size: 11.5px;
		color: var(--dim);
	}
	.legend span {
		margin: 0 6px;
	}
	.legend i {
		width: 11px;
		height: 11px;
		border-radius: 3px;
	}
	.zoom {
		position: absolute;
		z-index: 4;
		bottom: 24px;
		right: calc(max(24px, (100vw - 1440px) / 2 + 24px) + 380px);
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.zoom button {
		width: 34px;
		height: 34px;
		border-radius: 10px;
		border: 1px solid var(--line);
		background: rgba(255, 255, 255, 0.86);
		backdrop-filter: blur(10px);
		font-size: 17px;
		color: var(--muted);
		box-shadow: 0 6px 18px -10px rgba(15, 20, 30, 0.25);
		transition: color 150ms, border-color 150ms;
	}
	.zoom button:hover {
		color: var(--text);
		border-color: var(--line-2);
	}
	.zoom .reset {
		font-size: 11.5px;
		font-weight: 600;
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

	/* narrow: title and search on top, globe, then the panel as a sheet below */
	@media (max-width: 999px) {
		.world {
			height: auto;
			min-height: 0;
			overflow: visible;
			display: flex;
			flex-direction: column;
		}
		.top {
			position: relative;
			top: auto;
			left: auto;
			width: auto;
			padding: 20px 20px 0;
			order: 0;
		}
		.stage {
			position: relative;
			inset: auto;
			height: min(100vw, 640px);
			order: 1;
		}
		.panel {
			position: relative;
			inset: auto;
			width: auto;
			margin: 0 16px 32px;
			order: 2;
		}
		.legend {
			position: relative;
			left: auto;
			bottom: auto;
			order: 1;
			justify-content: center;
			margin: -8px 0 16px;
		}
		.zoom {
			display: none;
		}
		.top::before {
			display: none;
		}
	}
</style>
