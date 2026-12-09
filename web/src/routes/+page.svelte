<script lang="ts">
	import HeatField from '#lib/HeatField.svelte';
	import Avatar from '#lib/Avatar.svelte';
	import Sparkline from '#lib/Sparkline.svelte';
	import Counter from '#lib/Counter.svelte';
	import { goto } from '$app/navigation';
	import { fmt } from '#lib/data';
	import Seo from '#lib/Seo.svelte';
	import { SITE_NAME, abs } from '#lib/site';

	let { data } = $props();
	const locs = $derived(data.index.locations);
	const countries = $derived(locs.filter((l) => l.kind === 'world' || l.kind === 'country'));
	const places = $derived(locs.filter((l) => l.kind === 'city' || l.kind === 'region'));
	const total = $derived(locs.reduce((a, l) => a + l.commits, 0));

	let q = $state('');
	let focused = $state(false);
	const norm = (s: string) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
	const matches = $derived(q.trim() ? locs.filter((l) => norm(l.name).includes(norm(q.trim()))).slice(0, 6) : []);
	let sel = $state(0);
	$effect(() => {
		void q;
		sel = 0;
	});
	function key(e: KeyboardEvent) {
		if (e.key === 'ArrowDown') (sel = Math.min(matches.length - 1, sel + 1)), e.preventDefault();
		else if (e.key === 'ArrowUp') (sel = Math.max(0, sel - 1)), e.preventDefault();
		else if (e.key === 'Enter' && matches[sel]) goto(`/${matches[sel].slug}`);
	}

	const WORDS = ['commit', 'merge', 'review', 'repo', 'star'];
	let w = $state(0);
	let widths = $state<number[]>([]);
	$effect(() => {
		const id = setInterval(() => (w = (w + 1) % WORDS.length), 2400);
		return () => clearInterval(id);
	});

	function spot(e: PointerEvent) {
		const el = e.currentTarget as HTMLElement;
		const r = el.getBoundingClientRect();
		el.style.setProperty('--mx', `${e.clientX - r.left}px`);
		el.style.setProperty('--my', `${e.clientY - r.top}px`);
	}
</script>

<Seo
	title="committed · Top GitHub developers by country and city, uncapped"
	description="The most active GitHub developers in every country and city, ranked by commits, merged pull requests, reviews, reach and a score you can tune. No caps, nobody hidden."
	path="/"
	noindex={data.index.preview}
	jsonld={[
		{ '@context': 'https://schema.org', '@type': 'WebSite', name: SITE_NAME, url: abs('/'), description: 'Uncapped GitHub developer rankings by location.' },
		{ '@context': 'https://schema.org', '@type': 'Organization', name: SITE_NAME, url: abs('/'), logo: abs('/icon-512.png'), sameAs: ['https://github.com/braedonsaunders/committed'] },
		{
			'@context': 'https://schema.org',
			'@type': 'ItemList',
			name: 'GitHub developer rankings by location',
			itemListElement: locs.map((l, i) => ({ '@type': 'ListItem', position: i + 1, name: `Top GitHub developers in ${l.name}`, url: abs(`/${l.slug}`) }))
		}
	]}
/>

<section class="hero">
	<div class="field"><HeatField cell={13} gap={5} /></div>
	<div class="wrap inner">
		{#if data.index.preview}<div class="preview"><i></i>Design preview · fictional developers</div>{/if}
		<h1>
			<span class="l1">Every</span>
			<span class="roll" aria-live="polite" style="width:{widths[w] ? widths[w] + 'px' : 'auto'}">
				{#each WORDS as word, i}<span bind:offsetWidth={widths[i]} class:on={i === w} class:past={i === (w + WORDS.length - 1) % WORDS.length}>{word}</span>{/each}
			</span>
			<span class="l3">counts.</span>
		</h1>
		<p class="lede">
			The most active developers on GitHub, wherever you are. Commits, merged PRs, reviews and reach, ranked side by side.
			<strong>No caps. Nobody hidden.</strong>
		</p>

		<div class="finder" class:focused>
			<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
			<input bind:value={q} onkeydown={key} onfocus={() => (focused = true)} onblur={() => setTimeout(() => (focused = false), 150)} placeholder="Where do you commit?" spellcheck="false" />
			<span class="kbd">⌘K</span>
			{#if focused && matches.length}
				<ul>
					{#each matches as l, i (l.slug)}
						<li><a href="/{l.slug}" class:sel={i === sel} onmouseenter={() => (sel = i)}><span>{l.flag}</span>{l.name}<em>{l.parent ?? ''}</em><b class="num">{fmt(l.commits)} commits</b></a></li>
					{/each}
				</ul>
			{/if}
		</div>

		<div class="stats">
			<div><span class="num"><Counter value={locs.length} duration={1400} format={(n) => Math.round(n).toString()} /></span> places</div>
			<div><span class="num"><Counter value={total} duration={2200} /></span> commits counted</div>
			<div><span class="num">12</span> metrics</div>
			<div><span class="num">0</span> caps</div>
		</div>
	</div>
</section>

{#snippet card(l: (typeof locs)[number], i: number)}
	<a href="/{l.slug}" class="card" style="--i:{i}" onpointermove={spot}>
		<span class="top">
			<span class="flag">{l.flag}</span>
			<span class="nm">{l.name}<span class="lc"><b class="num">{fmt(l.commits)}</b> commits</span></span>
			<span class="go">→</span>
		</span>
		<span class="spark"><Sparkline values={l.leader.weeks} width={240} height={40} delay={200 + i * 40} /></span>
		<span class="lead">
			<Avatar login={l.leader.login} name={l.leader.name} src={l.leader.avatar} size={22} />
			<span class="ln">{l.leader.name ?? l.leader.login}</span>
		</span>
	</a>
{/snippet}

<section class="wrap grid-sec">
	<header><h2>Countries</h2><span>Each place's most-followed developers: 1,000, more in bigger communities</span></header>
	<div class="grid">
		{#each countries as l, i (l.slug)}{@render card(l, i)}{/each}
	</div>
</section>

{#if places.length}
<section class="wrap grid-sec">
	<header><h2>Cities & regions</h2><span>Closer to home</span></header>
	<div class="grid">
		{#each places as l, i (l.slug)}{@render card(l, i)}{/each}
	</div>
</section>
{/if}

<section class="wrap manifesto">
	<div class="m">
		<h3>Why another leaderboard?</h3>
		<p>
			The original rankings started hiding anyone over a fixed yearly limit: 7,500 commits, then you vanish. That catches commit farms, and it also
			catches the people shipping the most. Development has changed. Agents write code now, and good engineers ship more than ever.
		</p>
		<p>
			So we stopped hiding people and started showing more. Every metric is on the table: merged PRs, reviews, how many repos you touched and how many
			stars those repos carry. A single-repo farm can top <em>Commits</em>, but it won't top <em>Score</em>, and you can see exactly why.
		</p>
		<a href="/about">How the score works →</a>
	</div>
</section>

<style>
	.hero {
		position: relative;
		padding: 52px 0 40px;
		overflow: hidden;
	}
	.field {
		position: absolute;
		inset: -64px 0 0;
	}
	.inner {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
	}
	.preview {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		padding: 5px 12px;
		border-radius: 999px;
		font-size: 12px;
		color: var(--accent);
		border: 1px solid color-mix(in oklab, var(--accent) 28%, transparent);
		background: color-mix(in oklab, var(--accent) 7%, rgba(250, 250, 248, 0.6));
		backdrop-filter: blur(8px);
		animation: in 800ms var(--ease) both;
	}
	.preview i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: var(--accent);
		animation: pulse 2s infinite;
	}
	@keyframes pulse {
		50% {
			opacity: 0.3;
		}
	}
	h1 {
		margin: 20px 0 16px;
		font-size: clamp(44px, 7vw, 92px);
		font-weight: 650;
		letter-spacing: -0.055em;
		line-height: 1;
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: baseline;
		column-gap: 0.24em;
	}
	.l1,
	.l3 {
		background: linear-gradient(180deg, #0b0c0f 45%, #5d6270);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		animation: in 1s var(--ease) both;
	}
	.l3 {
		animation-delay: 240ms;
	}
	.roll {
		position: relative;
		display: grid;
		height: 1.12em;
		overflow: hidden;
		grid-template-columns: minmax(0, 1fr);
		justify-items: center;
		transition: width 700ms var(--ease);
		animation: in 1s var(--ease) 120ms both;
	}
	.roll span {
		grid-area: 1 / 1;
		padding: 0 0.16em 0 0.02em;
		white-space: nowrap;
		background: linear-gradient(100deg, var(--accent), #0ea5e9 55%, #8b5cf6);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		transform: translateY(100%);
		opacity: 0;
		filter: blur(8px);
		transition: transform 800ms var(--ease), opacity 600ms, filter 600ms;
	}
	.roll span.on {
		transform: translateY(0);
		opacity: 1;
		filter: blur(0);
	}
	.roll span.past {
		transform: translateY(-100%);
	}
	@keyframes in {
		from {
			opacity: 0;
			filter: blur(12px);
			translate: 0 24px;
		}
	}
	.lede {
		max-width: 620px;
		margin: 0;
		font-size: clamp(16px, 1.8vw, 19px);
		line-height: 1.55;
		color: var(--muted);
		text-wrap: balance;
		animation: in 1s var(--ease) 360ms both;
	}
	.lede strong {
		color: var(--text);
		font-weight: 550;
	}
	.finder {
		position: relative;
		margin-top: 28px;
		width: min(520px, 100%);
		display: flex;
		align-items: center;
		gap: 12px;
		height: 56px;
		padding: 0 14px 0 18px;
		border-radius: 16px;
		background: rgba(255, 255, 255, 0.85);
		border: 1px solid var(--line-2);
		backdrop-filter: blur(14px);
		color: var(--dim);
		box-shadow: 0 20px 60px -30px rgba(20, 28, 45, 0.16);
		transition: border-color 300ms, box-shadow 400ms;
		animation: in 1s var(--ease) 480ms both;
	}
	.finder.focused {
		border-color: color-mix(in oklab, var(--accent) 55%, transparent);
		box-shadow: 0 0 0 5px color-mix(in oklab, var(--accent) 10%, transparent), 0 20px 80px -20px color-mix(in oklab, var(--accent) 40%, transparent);
	}
	.finder input {
		flex: 1;
		background: none;
		border: 0;
		outline: 0;
		font-size: 17px;
		color: var(--text);
	}
	.finder input::placeholder {
		color: var(--dim);
	}
	.finder ul {
		position: absolute;
		top: calc(100% + 8px);
		left: 0;
		right: 0;
		list-style: none;
		margin: 0;
		padding: 6px;
		border-radius: 14px;
		background: rgba(255, 255, 255, 0.96);
		border: 1px solid var(--line-2);
		box-shadow: 0 30px 80px -20px rgba(20, 28, 45, 0.16);
		text-align: left;
		z-index: 5;
	}
	.finder li a {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 12px;
		border-radius: 10px;
		color: var(--text);
	}
	.finder li a.sel {
		background: var(--panel-2);
	}
	.finder em {
		font-style: normal;
		color: var(--dim);
		font-size: 13px;
		flex: 1;
	}
	.finder b {
		font-weight: 400;
		color: var(--dim);
		font-size: 12px;
	}
	.stats {
		display: flex;
		gap: 36px;
		margin-top: 28px;
		color: var(--dim);
		font-size: 13px;
		flex-wrap: wrap;
		justify-content: center;
		animation: in 1s var(--ease) 600ms both;
	}
	.stats .num {
		color: var(--text);
		font-size: 15px;
		font-weight: 600;
		margin-right: 4px;
	}

	.grid-sec {
		margin-top: 40px;
	}
	.grid-sec header {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		margin-bottom: 18px;
		padding-bottom: 14px;
		border-bottom: 1px solid var(--line);
	}
	h2 {
		margin: 0;
		font-size: 20px;
		font-weight: 600;
		letter-spacing: -0.02em;
	}
	.grid-sec header span {
		color: var(--dim);
		font-size: 13px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(208px, 1fr));
		gap: 12px;
	}
	.card {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: 18px;
		border-radius: 18px;
		border: 1px solid var(--line);
		background:
			radial-gradient(360px circle at var(--mx, -100px) var(--my, -100px), color-mix(in oklab, var(--accent) 9%, transparent), transparent 60%),
			var(--surface);
		box-shadow: 0 1px 2px rgba(20, 28, 45, 0.04), 0 8px 24px -16px rgba(20, 28, 45, 0.14);
		transition: border-color 300ms, transform 400ms var(--ease), box-shadow 400ms;
		animation: in 800ms var(--ease) calc(var(--i) * 45ms) both;
		overflow: hidden;
	}
	.card:hover {
		border-color: color-mix(in oklab, var(--accent) 30%, var(--line));
		transform: translateY(-3px);
		box-shadow: 0 24px 60px -30px color-mix(in oklab, var(--accent) 50%, transparent);
	}
	.top {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.flag {
		font-size: 20px;
	}
	.nm {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		font-weight: 600;
		font-size: 16px;
		letter-spacing: -0.01em;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.nm .lc {
		font-weight: 400;
		letter-spacing: 0;
	}
	.go {
		position: absolute;
		right: 16px;
		color: var(--dim);
		transform: translateX(-6px);
		opacity: 0;
		transition: all 300ms var(--ease);
	}
	.card:hover .go {
		transform: none;
		opacity: 1;
		color: var(--accent);
	}
	.spark :global(svg) {
		width: 100%;
		height: 40px;
	}
	.lead {
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 12.5px;
		color: var(--muted);
	}
	.ln {
		flex: 1;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.lc {
		color: var(--dim);
		font-size: 11.5px;
	}
	.lc b {
		color: var(--muted);
		font-weight: 500;
	}
	.lead::before {
		content: '#1';
		font-size: 10.5px;
		font-weight: 600;
		color: var(--gold);
		margin-right: 2px;
	}

	.manifesto {
		margin-top: 110px;
	}
	.m {
		max-width: 680px;
		margin: 0 auto;
		padding: 40px;
		border-radius: 24px;
		border: 1px solid var(--line);
		background: radial-gradient(600px circle at 0% 0%, color-mix(in oklab, var(--accent) 8%, transparent), transparent 60%), var(--panel);
	}
	h3 {
		margin: 0 0 16px;
		font-size: 24px;
		letter-spacing: -0.03em;
		font-weight: 600;
	}
	.m p {
		color: var(--muted);
		line-height: 1.7;
		margin: 0 0 14px;
	}
	.m em {
		color: var(--text);
		font-style: normal;
	}
	.m a {
		color: var(--accent);
		font-size: 14px;
	}
</style>
