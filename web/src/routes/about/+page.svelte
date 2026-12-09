<script lang="ts">
	import { METRICS, RECIPES, metric } from '#lib/data';
	import type { ScoreInput } from '#lib/data';
	import Seo from '#lib/Seo.svelte';
</script>

<Seo
	title="How committed ranks GitHub developers: metrics, score and no caps"
	description="How committed ranks the most active GitHub developers in each location: commits, merged PRs, reviews, reach, repos and active days, blended into a tunable percentile score. No activity caps."
	path="/about"
	jsonld={[
		{
			'@context': 'https://schema.org',
			'@type': 'FAQPage',
			mainEntity: [
				{ q: 'How are developers chosen?', a: 'For each place, its most-followed GitHub users who list it as their location: 1,000, or one for about every 275 users in bigger communities, up to 10,000. They are ranked on their last 12 months of public activity. Worldwide pools everyone from every place.' },
				{ q: 'How is the score calculated?', a: 'Each metric becomes a percentile within the location; the score is a weighted average of those percentiles from 0 to 100. Recipes change the weights, and you can tune them yourself.' },
				{ q: 'Are prolific developers removed?', a: 'No. There are no activity caps. Accounts with nearly all commits in one starless repository are labelled, and can optionally be hidden.' },
				{ q: 'How do I get removed?', a: 'Open an issue titled "Remove me" on github.com/braedonsaunders/committed from the GitHub account you want removed. It disappears from every page at the next refresh.' },
				{ q: 'How do I get listed?', a: 'Set your GitHub profile location to the place you want to be ranked in. Turn on private contribution counts on GitHub if you want those included.' }
			].map((x) => ({ '@type': 'Question', name: x.q, acceptedAnswer: { '@type': 'Answer', text: x.a } }))
		}
	]}
/>

<article class="wrap">
	<p class="eyebrow">How it works</p>
	<h1>Show everything.<br /><span>Hide no one.</span></h1>
	<p class="lede">
		For each place, we take its most-followed GitHub users who list it as their location (1,000, or one for about every 275 users in bigger communities), read their last twelve months of public activity, and
		rank them every way that matters.
	</p>

	<section>
		<h2>The metrics</h2>
		<div class="metrics">
			{#each METRICS.filter((m) => m.key !== 'score') as m, i}
				<div class="metric" style="--h:{m.hue}; --i:{i}">
					<i></i>
					<strong>{m.label}</strong>
					<span>{m.hint}</span>
				</div>
			{/each}
		</div>
	</section>

	<section>
		<h2>The score</h2>
		<p>
			Every metric is turned into a percentile within the location, so a Vancouver developer is compared with Vancouver developers. The score is a
			weighted average of those percentiles, from 0 to 100. Being first in one metric can't carry you on its own: a thousand-commit-a-day bot with one
			starless repo tops <em>Commits</em> and sinks on <em>Score</em>.
		</p>
		<div class="recipes">
			{#each RECIPES as r}
				<div class="recipe">
					<strong>{r.label}</strong>
					<span>{r.blurb}</span>
					<div class="stack">
						{#each Object.entries(r.weights) as [k, w]}
							<b style="flex:{w}; background:{metric(k as ScoreInput).hue}" title="{metric(k as ScoreInput).label} {w}%"></b>
						{/each}
					</div>
					<ul>
						{#each Object.entries(r.weights) as [k, w]}<li><i style="background:{metric(k as ScoreInput).hue}"></i>{metric(k as ScoreInput).label}<span class="num">{w}</span></li>{/each}
					</ul>
				</div>
			{/each}
		</div>
		<p>Or open <em>Tune</em> on any leaderboard and drag the weights yourself. The rows re-rank as you drag.</p>
	</section>

	<section>
		<h2>No caps</h2>
		<p>
			Nobody is removed for being too active. Accounts that put nearly all their commits into a single repository with no stars are labelled
			<span class="tag">single repo</span>, and there's a switch to hide them if you want. They're never removed by default.
		</p>
	</section>

	<section>
		<h2>Don't want to be listed?</h2>
		<p>
			Open an issue titled <em>Remove me</em> on <a href="https://github.com/braedonsaunders/committed/issues/new?title=Remove%20me">github.com/braedonsaunders/committed</a>
			from the account you want removed. It comes off every leaderboard and profile page at the next refresh, and stays off.
		</p>
	</section>

	<section>
		<h2>Where the data comes from</h2>
		<p>
			GitHub's public GraphQL API, refreshed every few days per location. Private contributions only appear as the total GitHub shows on your profile.
			To be listed, set your GitHub location to the place you want to be ranked in and turn on private contribution counts if you want those included.
		</p>
		<p class="small">
			committed is a fork of <a href="https://github.com/ashkulz/committers.top">committers.top</a> by Ashish Kulkarni, MIT licensed. Thank you for years
			of rankings.
		</p>
	</section>
</article>

<style>
	article {
		max-width: 820px;
		padding-top: 80px;
	}
	.eyebrow {
		color: var(--accent);
		font-size: 13px;
		margin: 0;
	}
	h1 {
		font-size: clamp(44px, 7vw, 84px);
		letter-spacing: -0.055em;
		line-height: 0.95;
		margin: 16px 0 24px;
		font-weight: 650;
		animation: in 1s var(--ease) both;
	}
	h1 span {
		color: var(--dim);
	}
	.lede {
		font-size: 19px;
		line-height: 1.6;
		color: var(--muted);
		max-width: 640px;
	}
	section {
		margin-top: 72px;
	}
	h2 {
		font-size: 13px;
		text-transform: uppercase;
		letter-spacing: 0.1em;
		color: var(--muted);
		font-weight: 500;
		margin: 0 0 20px;
	}
	section p {
		color: var(--muted);
		line-height: 1.75;
		font-size: 16px;
	}
	em {
		font-style: normal;
		color: var(--text);
	}
	.metrics {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(240px, 1fr));
		gap: 10px;
	}
	.metric {
		display: grid;
		grid-template-columns: 10px 1fr;
		gap: 4px 12px;
		padding: 16px;
		border-radius: 14px;
		border: 1px solid var(--line);
		background: var(--panel);
		animation: in 700ms var(--ease) calc(var(--i) * 40ms) both;
	}
	.metric i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--h);
		box-shadow: 0 0 12px var(--h);
		margin-top: 6px;
	}
	.metric span {
		grid-column: 2;
		color: var(--dim);
		font-size: 13px;
		line-height: 1.5;
	}
	.recipes {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
		gap: 10px;
		margin: 24px 0;
	}
	.recipe {
		padding: 16px;
		border-radius: 14px;
		border: 1px solid var(--line);
		background: var(--panel);
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.recipe > span {
		color: var(--dim);
		font-size: 12.5px;
	}
	.stack {
		display: flex;
		gap: 2px;
		height: 6px;
		border-radius: 6px;
		overflow: hidden;
		margin: 8px 0 4px;
	}
	.recipe ul {
		list-style: none;
		margin: 0;
		padding: 0;
		font-size: 12px;
		color: var(--muted);
	}
	.recipe li {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 2px 0;
	}
	.recipe li i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
	}
	.recipe li span {
		margin-left: auto;
		color: var(--dim);
	}
	.tag {
		font-size: 10px;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		padding: 2px 6px;
		border-radius: 6px;
		color: #dc2626;
		background: rgba(220, 38, 38, 0.06);
		border: 1px solid rgba(220, 38, 38, 0.2);
	}
	.small {
		font-size: 13.5px !important;
		color: var(--dim) !important;
	}
	a {
		color: var(--accent);
	}
	@keyframes in {
		from {
			opacity: 0;
			translate: 0 16px;
			filter: blur(8px);
		}
	}
</style>
