<script lang="ts">
	let { onsearch }: { onsearch: () => void } = $props();
	let scrolled = $state(false);
</script>

<svelte:window onscroll={() => (scrolled = scrollY > 8)} />

<header class:scrolled>
	<div class="wrap bar">
		<a href="/" class="brand" aria-label="committed home">
			<span class="glyph" aria-hidden="true">
				{#each [0.25, 0.5, 1, 0.5, 1, 0.7, 1, 0.7, 0.35] as o, i}<i style="--o:{o}; --i:{i}"></i>{/each}
			</span>
			<span class="word">committed</span>
		</a>
		<nav>
			<button class="search" onclick={onsearch}>
				<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><circle cx="11" cy="11" r="7" /><path d="m20 20-3.5-3.5" /></svg>
				<span>Locations</span>
				<span class="kbd">⌘K</span>
			</button>
			<a href="/about" class="link">How it works</a>
			<a href="https://github.com/braedonsaunders/committed" class="link gh" aria-label="GitHub">
				<svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor"><path d="M12 .5a11.5 11.5 0 0 0-3.64 22.41c.58.1.79-.25.79-.56v-2c-3.2.7-3.88-1.37-3.88-1.37-.52-1.33-1.28-1.69-1.28-1.69-1.05-.71.08-.7.08-.7 1.16.08 1.77 1.19 1.77 1.19 1.03 1.77 2.7 1.26 3.36.96.1-.75.4-1.26.73-1.55-2.56-.29-5.25-1.28-5.25-5.68 0-1.26.45-2.28 1.19-3.09-.12-.29-.52-1.46.11-3.05 0 0 .97-.31 3.17 1.18a11 11 0 0 1 5.77 0c2.2-1.49 3.17-1.18 3.17-1.18.63 1.59.23 2.76.11 3.05.74.81 1.19 1.83 1.19 3.09 0 4.41-2.7 5.38-5.27 5.67.41.36.78 1.06.78 2.14v3.17c0 .31.21.67.8.56A11.5 11.5 0 0 0 12 .5Z" /></svg>
			</a>
		</nav>
	</div>
</header>

<style>
	header {
		position: sticky;
		top: 0;
		z-index: 40;
		transition: background 300ms, border-color 300ms, backdrop-filter 300ms;
		border-bottom: 1px solid transparent;
	}
	header.scrolled {
		background: rgba(250, 250, 248, 0.72);
		backdrop-filter: blur(18px) saturate(1.5);
		border-bottom-color: var(--line);
	}
	.bar {
		height: 64px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 10px;
		font-weight: 600;
		letter-spacing: -0.02em;
		font-size: 16px;
	}
	.glyph {
		display: grid;
		grid-template-columns: repeat(3, 6px);
		gap: 2px;
	}
	.glyph i {
		width: 6px;
		height: 6px;
		border-radius: 1.5px;
		background: var(--accent);
		opacity: var(--o);
		animation: blink 3.2s ease-in-out calc(var(--i) * 0.27s) infinite;
	}
	.brand:hover .glyph i {
		animation-duration: 0.9s;
	}
	@keyframes blink {
		0%,
		100% {
			opacity: var(--o);
		}
		50% {
			opacity: calc(var(--o) * 0.25);
		}
	}
	nav {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		height: 34px;
		padding: 0 8px 0 12px;
		border-radius: 10px;
		border: 1px solid var(--line);
		background: var(--panel);
		color: var(--muted);
		font-size: 13px;
		transition: border-color 200ms, color 200ms, background 200ms;
	}
	.search:hover {
		border-color: var(--line-2);
		color: var(--text);
		background: var(--panel-2);
	}
	.link {
		height: 34px;
		display: inline-flex;
		align-items: center;
		padding: 0 12px;
		border-radius: 10px;
		color: var(--muted);
		font-size: 13px;
		transition: color 200ms, background 200ms;
	}
	.link:hover {
		color: var(--text);
		background: var(--panel);
	}
	@media (max-width: 640px) {
		.search span:not(.kbd),
		.link:not(.gh) {
			display: none;
		}
	}
</style>
