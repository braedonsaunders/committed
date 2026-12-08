<script lang="ts">
	import { slide } from 'svelte/transition';
	import { quintOut } from 'svelte/easing';
	import Avatar from './Avatar.svelte';
	import Counter from './Counter.svelte';
	import Sparkline from './Sparkline.svelte';
	import Heatmap from './Heatmap.svelte';
	import type { MetricKey, Ranked, ScoreInput } from './data';
	import { fmt, full, langColor, metric, profilePath } from './data';

	let {
		u,
		by,
		max,
		index,
		open,
		ranks,
		days = null,
		ontoggle
	}: {
		u: Ranked;
		by: MetricKey;
		max: number;
		index: number;
		open: boolean;
		ranks: Record<string, number>;
		days?: string | null;
		ontoggle: () => void;
	} = $props();

	const secondary = $derived(
		(by === 'score' ? (['commits', 'merged', 'reach'] as MetricKey[]) : (['score', ...(['commits', 'merged', 'reach', 'reviews'] as MetricKey[]).filter((k) => k !== by)].slice(0, 3) as MetricKey[]))
	);
	const value = $derived(u[by] as number);
	const bar = $derived(by === 'score' ? value / 100 : Math.sqrt(value / Math.max(1, max)));
	const delta = $derived(u.commitRank - u.rank);
	const top = (p: number) => {
		const t = Math.max(1, Math.ceil((1 - p) * 100));
		return t >= 50 ? `Bottom ${101 - t}%` : `Top ${t}%`;
	};
	const BARS: ScoreInput[] = ['commits', 'merged', 'reviews', 'reach', 'repos', 'activeDays', 'stars', 'followers'];
	const repoMax = $derived(Math.max(1, ...u.topRepos.map((r) => r.commits)));
</script>

<div class="row" role="listitem" class:open class:real={u.real} style="--i:{Math.min(index, 24)}">
	<div
		class="line"
		role="button"
		tabindex="0"
		aria-expanded={open}
		onclick={(e) => {
			if (!(e.target as HTMLElement).closest('a')) ontoggle();
		}}
		onkeydown={(e) => {
			if (e.key === 'Enter' || e.key === ' ') {
				e.preventDefault();
				ontoggle();
			}
		}}
	>
		<span class="rank num">
			<span class="n">{u.rank}</span>
			{#if by !== 'commits' && delta !== 0}
				<span class="delta" class:up={delta > 0} title="{Math.abs(delta)} places {delta > 0 ? 'higher' : 'lower'} than a commits-only ranking">
					{delta > 0 ? '↑' : '↓'}{Math.abs(delta)}
				</span>
			{/if}
		</span>
		<span class="who">
			<Avatar login={u.login} name={u.name} src={u.avatar} size={36} />
			<span class="id">
				<span class="nm">
					<a class="who-link" href={profilePath(u.login)}>{u.name ?? u.login}</a>
					{#if u.farm}<span class="tag" title="{Math.round(u.focus * 100)}% of commits in one repository with no stars">single repo</span>{/if}
					{#if u.real}<span class="tag live" title="Real numbers pulled from GitHub">real</span>{/if}
				</span>
				<span class="sub">
					@{u.login}
					{#each u.langs.slice(0, 3) as l}<i class="lang" style="--c:{langColor(l)}" title={l}></i>{/each}
					{#if u.topRepos[0]}<span class="toprepo"><span class="sl">/</span>{u.topRepos[0].name.split('/')[1]}<span class="st">★ {fmt(u.topRepos[0].stars)}</span></span>{/if}
				</span>
			</span>
		</span>
		<span class="trend"><Sparkline values={u.weeks} width={168} height={28} delay={Math.min(index, 24) * 30} /></span>
		{#each secondary as k, j}
			<span class="sec s{j}">
				<span class="v num">{fmt(u[k] as number, k)}</span>
				<span class="k">{metric(k).short}</span>
			</span>
		{/each}
		<span class="pri">
			<span class="v num"><Counter value={value} key={by} duration={900} /></span>
			<span class="track"><span class="fill" style="width:{Math.max(2, bar * 100)}%"></span></span>
		</span>
	</div>

	{#if open}
		<div class="detail" transition:slide={{ duration: 450, easing: quintOut }}>
			<div class="grid">
				<section class="cal">
					<header>
						<h4>Last 12 months</h4>
						<span class="num">{full(u.commits + u.prs + u.reviews + u.issues + u.private)} contributions</span>
					</header>
					{#if days}<Heatmap {days} cell={10} gap={3} />{:else}<div class="hm-skel"></div>{/if}
					<div class="facts">
						<div><b class="num">{u.activeDays}</b><span>active days</span></div>
						<div><b class="num">{u.streak}</b><span>day best streak</span></div>
						<div><b class="num">{Math.round(u.focus * 100)}%</b><span>in top repo</span></div>
						<div><b class="num">{full(u.private)}</b><span>private</span></div>
					</div>
				</section>
				<section class="pcts">
					<header><h4>Against {u.rank <= 3 ? 'the field' : 'everyone here'}</h4></header>
					{#each BARS as k, j}
						<div class="pct" style="--j:{j}">
							<span class="k">{metric(k).label}</span>
							<span class="v num">{fmt(u[k] as number)}</span>
							<span class="bar"><span style="width:{u.pct[k] * 100}%; background:{metric(k).hue}"></span></span>
							<span class="r num">#{ranks[k]}</span>
						</div>
					{/each}
				</section>
				<section class="repos">
					<header><h4>Where the commits went</h4><span>top {u.topRepos.length} of {u.repos} repos</span></header>
					{#each u.topRepos as r, j}
						<a class="repo" href="https://github.com/{r.name}" target="_blank" rel="noreferrer" style="--j:{j}">
							<span class="rn"><i class="lang" style="--c:{langColor(r.lang)}"></i>{r.name}</span>
							<span class="rs num">★ {fmt(r.stars)}</span>
							<span class="rc num">{full(r.commits)}</span>
							<span class="rb"><span style="width:{(r.commits / repoMax) * 100}%"></span></span>
						</a>
					{/each}
				</section>
			</div>
			<div class="foot">
				<span>{u.company}</span>
				<span class="foot-links"><a href={profilePath(u.login)}>Full profile →</a><a href="https://github.com/{u.login}" target="_blank" rel="noopener">GitHub ↗</a></span>
			</div>
		</div>
	{/if}
</div>

<style>
	.row {
		border-radius: 14px;
		border: 1px solid transparent;
		transition: background 250ms, border-color 250ms;
		animation: rise 700ms var(--ease) calc(var(--i) * 28ms) both;
	}
	.row:hover {
		background: var(--surface);
		border-color: var(--line);
	}
	.row.open {
		background: var(--surface);
		border-color: var(--line-2);
		box-shadow: 0 1px 2px rgba(20, 28, 45, 0.05), 0 24px 60px -36px color-mix(in oklab, var(--accent) 45%, rgba(20, 28, 45, 0.3));
	}
	.row.real .nm {
		color: var(--text);
	}
	.line {
		cursor: pointer;
		outline: none;
		border-radius: 14px;
		width: 100%;
		display: grid;
		grid-template-columns: 64px minmax(0, 1fr) 168px repeat(3, 74px) 148px;
		align-items: center;
		gap: 12px;
		padding: 10px 14px 10px 10px;
		text-align: left;
	}
	.rank {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		font-size: 15px;
		color: var(--muted);
	}
	.rank .n {
		font-weight: 600;
	}
	.row:nth-child(-n + 3) .rank .n {
		color: var(--text);
	}
	.delta {
		font-size: 10.5px;
		color: #dc2626;
		opacity: 0.75;
	}
	.delta.up {
		color: var(--accent);
	}
	.who {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
	}
	.id {
		display: flex;
		flex-direction: column;
		min-width: 0;
		gap: 2px;
	}
	.nm {
		font-weight: 550;
		font-size: 14.5px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.sub {
		display: flex;
		align-items: center;
		gap: 6px;
		color: var(--dim);
		font-size: 12.5px;
	}
	.lang {
		width: 7px;
		height: 7px;
		border-radius: 50%;
		background: var(--c);
		display: inline-block;
		box-shadow: 0 0 8px -1px var(--c);
		flex: none;
	}
	.toprepo {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		margin-left: 6px;
		color: var(--dim);
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.toprepo .sl {
		opacity: 0.4;
	}
	.toprepo .st {
		color: color-mix(in oklab, var(--gold) 70%, var(--dim));
		font-size: 11.5px;
	}
	.sub .lang:first-of-type {
		margin-left: 4px;
	}
	.tag {
		font-size: 10px;
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		padding: 2px 6px;
		border-radius: 6px;
		color: #dc2626;
		background: rgba(220, 38, 38, 0.06);
		border: 1px solid rgba(220, 38, 38, 0.2);
	}
	.tag.live {
		color: var(--accent);
		background: color-mix(in oklab, var(--accent) 10%, transparent);
		border-color: color-mix(in oklab, var(--accent) 25%, transparent);
	}
	.trend {
		opacity: 0.85;
	}
	.sec {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 2px;
	}
	.sec .v {
		font-size: 13px;
		color: var(--muted);
	}
	.sec .k {
		font-size: 10.5px;
		color: var(--dim);
		text-transform: uppercase;
		letter-spacing: 0.06em;
	}
	.pri {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 7px;
	}
	.pri .v {
		font-size: 18px;
		font-weight: 600;
	}
	.track {
		width: 100%;
		height: 3px;
		border-radius: 3px;
		background: rgba(15, 20, 30, 0.055);
		overflow: hidden;
		display: flex;
		justify-content: flex-end;
	}
	.fill {
		height: 100%;
		border-radius: 3px;
		background: linear-gradient(90deg, transparent, var(--accent));
		box-shadow: 0 0 12px var(--accent);
		transition: width 800ms var(--ease);
	}

	.detail {
		overflow: hidden;
	}
	.grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 32px 40px;
		padding: 12px 28px 8px 84px;
	}
	.cal {
		grid-column: 1 / -1;
		display: grid;
		grid-template-columns: auto 1fr;
		grid-template-rows: auto auto;
		column-gap: 40px;
		align-items: end;
	}
	.cal header {
		grid-column: 1 / -1;
	}
	.cal .facts {
		grid-template-columns: repeat(2, auto);
		justify-content: start;
		margin: 0;
		row-gap: 14px;
	}
	section header {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		gap: 12px;
		margin-bottom: 14px;
		color: var(--dim);
		font-size: 12px;
	}
	h4 {
		margin: 0;
		font-size: 11px;
		font-weight: 500;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		color: var(--muted);
	}
	.facts {
		display: grid;
		grid-template-columns: repeat(4, auto);
		gap: 18px;
		margin-top: 16px;
	}
	.facts div {
		display: flex;
		flex-direction: column;
	}
	.facts b {
		font-size: 18px;
		font-weight: 600;
	}
	.facts span {
		font-size: 11.5px;
		color: var(--dim);
	}
	.pct {
		display: grid;
		grid-template-columns: 92px 56px 1fr 40px;
		align-items: center;
		gap: 10px;
		font-size: 12.5px;
		padding: 4px 0;
		animation: rise 600ms var(--ease) calc(var(--j) * 40ms + 120ms) both;
	}
	.pct .k {
		color: var(--muted);
	}
	.pct .v {
		text-align: right;
	}
	.pct .r {
		color: var(--dim);
		text-align: right;
		font-size: 11.5px;
	}
	.bar {
		height: 6px;
		border-radius: 6px;
		background: rgba(15, 20, 30, 0.055);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		border-radius: 6px;
		animation: grow 1s var(--ease) calc(var(--j) * 50ms + 200ms) both;
		transform-origin: left;
	}
	.repo {
		display: grid;
		grid-template-columns: 1fr auto 56px;
		grid-template-rows: auto 3px;
		gap: 4px 12px;
		padding: 7px 8px;
		margin: 0 -8px;
		border-radius: 8px;
		font-size: 12.5px;
		transition: background 150ms;
		animation: rise 600ms var(--ease) calc(var(--j) * 50ms + 160ms) both;
	}
	.repo:hover {
		background: var(--panel-2);
	}
	.rn {
		display: flex;
		align-items: center;
		gap: 8px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.rs {
		color: var(--gold);
		opacity: 0.8;
	}
	.rc {
		color: var(--muted);
		text-align: right;
	}
	.rb {
		grid-column: 1 / -1;
		height: 3px;
		border-radius: 3px;
		background: rgba(15, 20, 30, 0.044);
	}
	.rb span {
		display: block;
		height: 100%;
		border-radius: 3px;
		background: color-mix(in oklab, var(--accent) 70%, transparent);
		animation: grow 900ms var(--ease) calc(var(--j) * 60ms + 260ms) both;
		transform-origin: left;
	}
	.foot {
		display: flex;
		justify-content: space-between;
		padding: 14px 24px 18px 84px;
		font-size: 12.5px;
		color: var(--dim);
	}
	.foot-links {
		display: flex;
		gap: 18px;
	}
	.foot a {
		color: var(--accent);
	}
	.line:focus-visible {
		box-shadow: 0 0 0 2px color-mix(in oklab, var(--accent) 50%, transparent);
	}
	.who-link {
		color: inherit;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.who-link:hover {
		color: var(--accent);
	}
	.hm-skel {
		width: 686px;
		max-width: 100%;
		height: 88px;
		border-radius: 8px;
		background: linear-gradient(90deg, var(--panel), var(--panel-2), var(--panel));
		background-size: 200% 100%;
		animation: shimmer 1.2s linear infinite;
	}
	@keyframes shimmer {
		to {
			background-position: -200% 0;
		}
	}
	@keyframes rise {
		from {
			opacity: 0;
			translate: 0 10px;
		}
	}
	@keyframes grow {
		from {
			transform: scaleX(0);
		}
	}
	@media (max-width: 1020px) {
		.line {
			grid-template-columns: 52px minmax(0, 1fr) repeat(2, 70px) 120px;
		}
		.trend,
		.s2 {
			display: none;
		}
		.grid,
		.cal {
			grid-template-columns: 1fr;
			padding-left: 20px;
		}
		.cal .facts {
			margin-top: 16px;
			grid-template-columns: repeat(4, auto);
		}
		.foot {
			padding-left: 20px;
		}
	}
	@media (max-width: 640px) {
		.line {
			grid-template-columns: 40px minmax(0, 1fr) 96px;
			padding-inline: 4px 8px;
		}
		.toprepo {
			display: none;
		}
		.sec {
			display: none;
		}
	}
</style>
