<script lang="ts">
	import Avatar from '#lib/Avatar.svelte';
	import Heatmap from '#lib/Heatmap.svelte';
	import HeatField from '#lib/HeatField.svelte';
	import Counter from '#lib/Counter.svelte';
	import Seo from '#lib/Seo.svelte';
	import type { MetricKey } from '#lib/data';
	import { fmt, full, langColor, locationPath, metric, profilePath } from '#lib/data';
	import { SITE_NAME, abs } from '#lib/site';
	import { PHRASE } from '#lib/og-kit.js';

	let { data } = $props();
	const p = $derived(data.profile);
	const u = $derived(p.user);
	const display = $derived(u.name ?? u.login);
	const year = $derived(new Date(p.generated).getUTCFullYear());
	const updated = $derived(new Date(p.generated).toLocaleDateString('en-US', { year: 'numeric', month: 'long', day: 'numeric', timeZone: 'UTC' }));

	const RANKED: MetricKey[] = ['score', 'commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars'];
	// their proudest placements: best rank first, smaller places break ties
	const best = $derived(
		p.placements
			.flatMap((pl) => RANKED.map((k) => ({ pl, k, r: pl.ranks[k] ?? 9999 })))
			.sort((a, b) => a.r - b.r || (a.k === 'score' ? -1 : 0) || a.pl.of - b.pl.of)
			.filter((x, i, arr) => arr.findIndex((y) => y.k === x.k) === i)
			.slice(0, 4)
	);
	const top = $derived(best[0]);
	const STATS: MetricKey[] = ['commits', 'merged', 'reviews', 'repos', 'reach', 'activeDays'];
	const repoMax = $derived(Math.max(1, ...u.topRepos.map((r) => r.commits)));

	const title = $derived(`${display} (@${u.login}) · GitHub stats & rankings ${year} | ${SITE_NAME}`);
	const description = $derived(
		`${display} made ${full(u.commits)} GitHub commits, merged ${full(u.merged)} pull requests and gave ${full(u.reviews)} reviews in the last 12 months.` +
			(top ? ` Ranked #${top.r} in ${top.pl.name} by ${metric(top.k).label.toLowerCase()}.` : '')
	);
	const jsonld = $derived([
		{
			'@context': 'https://schema.org',
			'@type': 'ProfilePage',
			dateModified: p.generated,
			mainEntity: {
				'@type': 'Person',
				name: display,
				alternateName: u.login,
				identifier: u.login,
				url: abs(profilePath(u.login)),
				image: u.avatar ?? undefined,
				sameAs: [`https://github.com/${u.login}`],
				knowsLanguage: undefined,
				knowsAbout: u.langs,
				interactionStatistic: [
					{ '@type': 'InteractionCounter', interactionType: 'https://schema.org/FollowAction', userInteractionCount: u.followers },
					{ '@type': 'InteractionCounter', interactionType: 'https://schema.org/WriteAction', userInteractionCount: u.commits }
				]
			}
		},
		{
			'@context': 'https://schema.org',
			'@type': 'BreadcrumbList',
			itemListElement: [
				{ '@type': 'ListItem', position: 1, name: SITE_NAME, item: abs('/') },
				...(p.placements[0] ? [{ '@type': 'ListItem', position: 2, name: p.placements[0].name, item: abs(locationPath(p.placements[0].slug)) }] : []),
				{ '@type': 'ListItem', position: p.placements[0] ? 3 : 2, name: display, item: abs(profilePath(u.login)) }
			]
		}
	]);

	const badgeLabel = $derived(top ? `#${top.r} in ${top.pl.name}` : 'ranked');
	const badgeUrl = $derived(`https://img.shields.io/badge/committed-${encodeURIComponent(badgeLabel.replace(/-/g, '--'))}-10b981?style=flat-square`);
	const badgeMd = $derived(`[![${badgeLabel} on committed](${badgeUrl})](${abs(profilePath(u.login))})`);
	const cardPath = $derived(`${profilePath(u.login)}/card.png`);
	const pageUrl = $derived(abs(profilePath(u.login)));
	const shareText = $derived(top ? `#${top.r} in ${top.pl.name} ${PHRASE[top.k as keyof typeof PHRASE]} on GitHub this year.` : `${display}'s GitHub year, ranked.`);
	const shares = $derived([
		{ label: 'Post on X', href: `https://x.com/intent/post?text=${encodeURIComponent(shareText)}&url=${encodeURIComponent(pageUrl)}` },
		{ label: 'LinkedIn', href: `https://www.linkedin.com/sharing/share-offsite/?url=${encodeURIComponent(pageUrl)}` },
		{ label: 'Bluesky', href: `https://bsky.app/intent/compose?text=${encodeURIComponent(`${shareText} ${pageUrl}`)}` }
	]);
	let linkCopied = $state(false);
	async function copyLink() {
		await navigator.clipboard.writeText(pageUrl);
		linkCopied = true;
		setTimeout(() => (linkCopied = false), 1600);
	}
	let copied = $state(false);
	async function copy() {
		await navigator.clipboard.writeText(badgeMd);
		copied = true;
		setTimeout(() => (copied = false), 1600);
	}
</script>

<Seo {title} {description} path={profilePath(u.login)} image={cardPath} type="profile" noindex={p.preview} {jsonld} />

<section class="hero">
	<div class="field"><HeatField intensity={0.75} /></div>
	<div class="wrap inner">
		<nav class="crumbs" aria-label="Breadcrumb">
			<a href="/">All places</a>
			{#if p.placements[0]}<span>/</span><a href={locationPath(p.placements[0].slug)}>{p.placements[0].name}</a>{/if}
		</nav>
		<div class="id">
			<Avatar login={u.login} name={u.name} src={u.avatar} size={84} ring="var(--accent)" />
			<div>
				<h1>{display}</h1>
				<p class="sub">
					<a href="https://github.com/{u.login}" rel="noopener" target="_blank">@{u.login}</a>
					{#if u.company}<span>· {u.company}</span>{/if}
					<span>· {full(u.followers)} followers</span>
					{#each u.langs as l}<span class="lang"><i style="background:{langColor(l)}"></i>{l}</span>{/each}
				</p>
			</div>
		</div>
		{#if best.length}
			<ul class="best">
				{#each best as b, i}
					<li style="--d:{i * 80}ms">
						<a href={locationPath(b.pl.slug, b.k)}>
							<span class="r num">#{b.r}</span>
							<span class="t">{metric(b.k).label}<em>{b.pl.flag} {b.pl.name}</em></span>
						</a>
					</li>
				{/each}
			</ul>
		{/if}
	</div>
</section>

<section class="wrap stats">
	{#each STATS as k}
		<div class="stat" style="--h:{metric(k).hue}">
			<span class="v"><Counter value={u[k] as number} duration={1400} /></span>
			<span class="k">{metric(k).label}</span>
		</div>
	{/each}
</section>

<section class="wrap panel cal">
	<header><h2>Last 12 months</h2><span class="num">{full(u.commits + u.prs + u.reviews + u.issues + u.private)} contributions · {u.activeDays} active days · {u.streak}-day best streak</span></header>
	{#if u.days}<Heatmap days={u.days} cell={14} gap={4} />{/if}
</section>

<div class="wrap two">
	<section class="panel">
		<header><h2>Where the commits went</h2><span>top {u.topRepos.length} of {u.repos} repos</span></header>
		{#each u.topRepos as r, j}
			<a class="repo" href="https://github.com/{r.name}" target="_blank" rel="noopener" style="--j:{j}">
				<span class="rn"><i style="background:{langColor(r.lang)}"></i>{r.name}</span>
				<span class="rs num">★ {fmt(r.stars)}</span>
				<span class="rc num">{full(r.commits)}</span>
				<span class="rb"><span style="width:{(r.commits / repoMax) * 100}%"></span></span>
			</a>
		{/each}
	</section>

	<section class="panel">
		<header><h2>Rankings</h2><span>{p.placements.length} {p.placements.length === 1 ? 'place' : 'places'}</span></header>
		<table>
			<thead>
				<tr><th>Place</th><th>Score</th><th>Commits</th><th>Merged</th><th>Reviews</th></tr>
			</thead>
			<tbody>
				{#each p.placements as pl}
					<tr>
						<th scope="row"><a href={locationPath(pl.slug)}>{pl.flag} {pl.name}</a></th>
						{#each ['score', 'commits', 'merged', 'reviews'] as const as k}
							<td class="num"><a href={locationPath(pl.slug, k)} class:gold={pl.ranks[k] === 1}>#{pl.ranks[k]}</a></td>
						{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</section>
</div>

<section class="wrap panel share">
	<a class="card" href={cardPath} download="{u.login}-committed.png" aria-label="Download the share card">
		<img src={cardPath} alt="{display}'s committed card: {shareText}" width="1200" height="630" loading="lazy" />
	</a>
	<div class="side">
		<h2>Share it</h2>
		<p>Links to this page show this card. It updates with every refresh of the rankings.</p>
		<div class="btns">
			{#each shares as s}<a class="btn" href={s.href} target="_blank" rel="noopener">{s.label}</a>{/each}
			<button class="btn" onclick={copyLink}>{linkCopied ? 'Copied ✓' : 'Copy link'}</button>
			<a class="btn" href={cardPath} download="{u.login}-committed.png">Download</a>
		</div>
		<div class="readme">
			<h2>Put it in your README</h2>
			<div class="row">
				<img src={badgeUrl} alt="{badgeLabel} on committed" height="20" />
				<button class="btn dark" onclick={copy}>{copied ? 'Copied ✓' : 'Copy Markdown'}</button>
			</div>
		</div>
	</div>
</section>

<p class="wrap stamp">Updated <time datetime={p.generated}>{updated}</time> · rolling 12 months · public GitHub data</p>

<style>
	.hero {
		position: relative;
		padding: 28px 0 24px;
		overflow: hidden;
	}
	.field {
		position: absolute;
		inset: -64px 0 0;
	}
	.inner {
		position: relative;
	}
	.crumbs {
		display: flex;
		gap: 6px;
		font-size: 13px;
		color: var(--dim);
	}
	.crumbs a {
		color: var(--muted);
	}
	.crumbs a:hover {
		color: var(--accent);
	}
	.id {
		display: flex;
		align-items: center;
		gap: 22px;
		margin-top: 18px;
	}
	h1 {
		margin: 0;
		font-size: clamp(34px, 5vw, 56px);
		font-weight: 650;
		letter-spacing: -0.045em;
		line-height: 1;
	}
	.sub {
		margin: 10px 0 0;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		color: var(--muted);
		font-size: 14px;
	}
	.sub a {
		color: var(--text);
		font-weight: 500;
	}
	.lang {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		margin-left: 6px;
		font-size: 12.5px;
	}
	.lang i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
	}
	.best {
		list-style: none;
		margin: 24px 0 0;
		padding: 0;
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
	}
	.best a {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 16px 10px 12px;
		border-radius: 14px;
		background: var(--surface);
		border: 1px solid var(--line);
		box-shadow: 0 8px 24px -16px rgba(20, 28, 45, 0.2);
		transition: transform 300ms var(--ease), border-color 300ms;
		animation: rise 700ms var(--ease) var(--d) both;
	}
	.best a:hover {
		transform: translateY(-2px);
		border-color: color-mix(in oklab, var(--accent) 40%, var(--line));
	}
	.best .r {
		font-size: 24px;
		font-weight: 700;
		letter-spacing: -0.04em;
		color: var(--accent);
	}
	.best li:first-child .r {
		color: var(--gold);
	}
	.best .t {
		display: flex;
		flex-direction: column;
		font-size: 13px;
		font-weight: 550;
	}
	.best em {
		font-style: normal;
		font-weight: 400;
		color: var(--dim);
		font-size: 12px;
	}
	.stats {
		display: grid;
		grid-template-columns: repeat(6, 1fr);
		gap: 10px;
		margin-top: 8px;
	}
	.stat {
		padding: 16px 18px;
		border-radius: 16px;
		background: var(--surface);
		border: 1px solid var(--line);
		display: flex;
		flex-direction: column;
		gap: 2px;
		position: relative;
		overflow: hidden;
	}
	.stat::before {
		content: '';
		position: absolute;
		inset: 0 0 auto;
		height: 2px;
		background: var(--h);
		opacity: 0.8;
	}
	.stat .v {
		font-size: 26px;
		font-weight: 650;
		letter-spacing: -0.04em;
	}
	.stat .k {
		font-size: 12px;
		color: var(--dim);
	}
	.panel {
		margin-top: 16px;
		padding: 22px 24px;
		border-radius: 20px;
		background: var(--surface);
		border: 1px solid var(--line);
		box-shadow: 0 10px 30px -24px rgba(20, 28, 45, 0.25);
	}
	.panel header {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 12px;
		margin-bottom: 16px;
		color: var(--dim);
		font-size: 12.5px;
	}
	h2 {
		margin: 0;
		font-size: 12px;
		font-weight: 600;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--muted);
	}
	.cal :global(svg) {
		width: 100%;
	}
	.two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px;
	}
	.two .panel {
		margin-top: 16px;
	}
	.repo {
		display: grid;
		grid-template-columns: 1fr auto 60px;
		grid-template-rows: auto 3px;
		gap: 5px 12px;
		padding: 8px 10px;
		margin: 0 -10px;
		border-radius: 10px;
		font-size: 13px;
		transition: background 150ms;
	}
	.repo:hover {
		background: var(--panel);
	}
	.rn {
		display: flex;
		align-items: center;
		gap: 8px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rn i {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		flex: none;
	}
	.rs {
		color: var(--gold);
	}
	.rc {
		color: var(--muted);
		text-align: right;
	}
	.rb {
		grid-column: 1 / -1;
		background: var(--panel-2);
		border-radius: 3px;
	}
	.rb span {
		display: block;
		height: 100%;
		border-radius: 3px;
		background: var(--accent);
		opacity: 0.7;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 13.5px;
	}
	th,
	td {
		padding: 9px 6px;
		text-align: right;
		border-bottom: 1px solid var(--line);
	}
	thead th {
		font-size: 11px;
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--dim);
	}
	th:first-child {
		text-align: left;
		font-weight: 500;
	}
	td a {
		color: var(--muted);
	}
	td a:hover,
	th a:hover {
		color: var(--accent);
	}
	td a.gold {
		color: var(--gold);
		font-weight: 700;
	}
	.share {
		display: grid;
		grid-template-columns: minmax(0, 1.35fr) minmax(260px, 1fr);
		gap: 32px;
		align-items: center;
	}
	@media (max-width: 820px) {
		.share {
			grid-template-columns: 1fr;
		}
	}
	.card {
		display: block;
		border-radius: 14px;
		overflow: hidden;
		border: 1px solid var(--line);
		box-shadow: 0 1px 2px rgba(15, 20, 30, 0.04), 0 12px 32px -12px rgba(15, 20, 30, 0.18);
		transition: transform 400ms var(--spring), box-shadow 400ms;
	}
	.card:hover {
		transform: translateY(-3px) rotate(-0.4deg);
		box-shadow: 0 1px 2px rgba(15, 20, 30, 0.04), 0 22px 44px -16px rgba(15, 20, 30, 0.26);
	}
	.card img {
		display: block;
		width: 100%;
		height: auto;
		aspect-ratio: 1200 / 630;
		background: var(--panel);
	}
	.side p {
		margin: 6px 0 16px;
		color: var(--dim);
		font-size: 13px;
	}
	.btns {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.btn {
		display: inline-flex;
		align-items: center;
		height: 36px;
		padding: 0 14px;
		border-radius: 10px;
		border: 1px solid var(--line);
		background: var(--surface);
		color: var(--text);
		font-size: 13px;
		font-weight: 550;
		text-decoration: none;
		transition: transform 200ms var(--spring), border-color 200ms;
	}
	.btn:hover {
		border-color: color-mix(in srgb, var(--accent) 45%, var(--line));
	}
	.btn:active {
		transform: scale(0.96);
	}
	.btn.dark {
		background: var(--text);
		color: var(--bg);
		border-color: var(--text);
	}
	.readme {
		margin-top: 24px;
		padding-top: 20px;
		border-top: 1px solid var(--line);
	}
	.readme .row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		margin-top: 12px;
	}
	.stamp {
		text-align: center;
		color: var(--dim);
		font-size: 12px;
		margin-top: 32px;
	}
	@keyframes rise {
		from {
			opacity: 0;
			translate: 0 10px;
		}
	}
	@media (max-width: 900px) {
		.stats {
			grid-template-columns: repeat(3, 1fr);
		}
		.two {
			grid-template-columns: 1fr;
		}
	}
</style>
