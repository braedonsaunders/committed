<script lang="ts">
	let { login, name = null, src = null, size = 36, ring = null }: { login: string; name?: string | null; src?: string | null; size?: number; ring?: string | null } = $props();

	function h(s: string) {
		let x = 2166136261;
		for (const c of s) x = Math.imul(x ^ c.charCodeAt(0), 16777619);
		return x >>> 0;
	}
	const seed = $derived(h(login));
	const a = $derived(seed % 360);
	const b = $derived((a + 40 + (seed >> 9) % 80) % 360);
	const initials = $derived(
		(name ?? login)
			.split(/\s+/)
			.map((p) => p[0])
			.join('')
			.slice(0, 2)
			.toUpperCase()
	);
	let failed = $state(false);
</script>

<span class="av" class:ring={!!ring} style="--s:{size}px; --ring:{ring ?? 'transparent'}">
	{#if src && !failed}
		<img {src} alt="" width={size} height={size} loading="lazy" onerror={() => (failed = true)} />
	{:else}
		<span
			class="gen"
			style="background: radial-gradient(circle at {30 + (seed % 40)}% {20 + ((seed >> 4) % 40)}%, hsl({a} 75% 62%), transparent 70%), linear-gradient(135deg, hsl({a} 55% 38%), hsl({b} 60% 22%));"
		>
			<span style="font-size: {Math.max(9, size * 0.36)}px">{initials}</span>
		</span>
	{/if}
</span>

<style>
	.av {
		position: relative;
		display: inline-grid;
		place-items: center;
		width: var(--s);
		height: var(--s);
		border-radius: 50%;
		flex: none;
	}
	.av.ring::before {
		content: '';
		position: absolute;
		inset: -3px;
		border-radius: 50%;
		background: conic-gradient(from var(--spin, 0deg), var(--ring), transparent 35%, var(--ring) 55%, transparent 80%, var(--ring));
		animation: spin 6s linear infinite;
		filter: drop-shadow(0 0 10px var(--ring));
	}
	.av.ring::after {
		content: '';
		position: absolute;
		inset: -1px;
		border-radius: 50%;
		background: var(--bg);
	}
	img,
	.gen {
		position: relative;
		z-index: 1;
		width: 100%;
		height: 100%;
		border-radius: 50%;
		object-fit: cover;
		box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.08);
	}
	.gen {
		display: grid;
		place-items: center;
		font-weight: 600;
		letter-spacing: 0.02em;
		color: rgba(255, 255, 255, 0.92);
		text-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
	}
	@property --spin {
		syntax: '<angle>';
		inherits: false;
		initial-value: 0deg;
	}
	@keyframes spin {
		to {
			--spin: 360deg;
		}
	}
</style>
