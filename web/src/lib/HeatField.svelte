<script lang="ts">
	// A living contribution graph: a field of cells with a slow wave of activity
	// rolling through it, brightening under the cursor.
	import { onMount } from 'svelte';

	let { intensity = 1, cell = 12, gap = 4 }: { intensity?: number; cell?: number; gap?: number } = $props();

	let canvas: HTMLCanvasElement;

	onMount(() => {
		const ctx = canvas.getContext('2d')!;
		const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
		let w = 0, h = 0, cols = 0, rows = 0, dpr = 1;
		let seeds = new Float32Array(0);
		let mx = -9999, my = -9999, tmx = -9999, tmy = -9999;
		let raf = 0, visible = true, t0 = performance.now();
		let accent = [62, 240, 160];
		let accentAt = 0;

		const step = cell + gap;
		const resize = () => {
			const r = canvas.getBoundingClientRect();
			dpr = Math.min(2, devicePixelRatio || 1);
			w = r.width;
			h = r.height;
			canvas.width = Math.round(w * dpr);
			canvas.height = Math.round(h * dpr);
			cols = Math.ceil(w / step) + 1;
			rows = Math.ceil(h / step) + 1;
			seeds = new Float32Array(cols * rows);
			for (let i = 0; i < seeds.length; i++) seeds[i] = Math.random();
		};

		const readAccent = () => {
			const c = getComputedStyle(canvas).getPropertyValue('--accent').trim();
			const m = c.match(/#([0-9a-f]{6})/i);
			if (m) {
				const n = parseInt(m[1], 16);
				accent = [(n >> 16) & 255, (n >> 8) & 255, n & 255];
			} else {
				const r = c.match(/rgba?\(([^)]+)\)/);
				if (r) accent = r[1].split(/[ ,]+/).slice(0, 3).map(Number);
			}
		};

		const LEVELS = 7;
		const paths: Path2D[] = [];
		const draw = (now: number) => {
			if (now - accentAt > 120) {
				readAccent();
				accentAt = now;
			}
			mx += (tmx - mx) * 0.08;
			my += (tmy - my) * 0.08;
			const t = reduce ? 0 : (now - t0) / 1000;
			ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
			ctx.clearRect(0, 0, w, h);
			for (let l = 0; l < LEVELS; l++) paths[l] = new Path2D();
			const ox = (w - (cols - 1) * step) / 2;
			for (let y = 0; y < rows; y++) {
				for (let x = 0; x < cols; x++) {
					const s = seeds[y * cols + x];
					const px = ox + x * step, py = y * step;
					// two travelling waves + per-cell personality
					const wave = Math.sin(x * 0.11 - t * 0.7 + Math.sin(y * 0.15 + t * 0.2) * 1.6) * 0.5 + 0.5;
					const wave2 = Math.sin((x + y) * 0.05 + t * 0.35) * 0.5 + 0.5;
					let v = s * 0.55 + wave * wave2 * 0.75 - 0.42;
					const dx = px - mx, dy = py - my;
					const d = Math.sqrt(dx * dx + dy * dy);
					v += Math.max(0, 1 - d / 190) * 0.9 * (0.4 + s * 0.6);
					v *= intensity;
					if (v <= 0.02) continue;
					const l = Math.min(LEVELS - 1, Math.floor(v * LEVELS));
					paths[l].roundRect(px, py, cell, cell, 3);
				}
			}
			const [r, g, b] = accent;
			for (let l = 0; l < LEVELS; l++) {
				ctx.fillStyle = `rgba(${r},${g},${b},${0.035 + (l / (LEVELS - 1)) ** 1.6 * 0.6})`;
				ctx.fill(paths[l]);
			}
			// dim base grid so the field reads as a calendar even when quiet
			if (visible && !reduce) raf = requestAnimationFrame(draw);
		};

		const onMove = (e: PointerEvent) => {
			const r = canvas.getBoundingClientRect();
			tmx = e.clientX - r.left;
			tmy = e.clientY - r.top;
			if (mx < -1000) {
				mx = tmx;
				my = tmy;
			}
		};
		const onLeave = () => {
			tmx = -9999;
			tmy = -9999;
		};

		resize();
		const ro = new ResizeObserver(() => resize());
		ro.observe(canvas);
		const io = new IntersectionObserver(([e]) => {
			visible = e.isIntersecting;
			cancelAnimationFrame(raf);
			if (visible) raf = requestAnimationFrame(draw);
		});
		io.observe(canvas);
		addEventListener('pointermove', onMove, { passive: true });
		document.addEventListener('pointerleave', onLeave);
		raf = requestAnimationFrame(draw);
		return () => {
			cancelAnimationFrame(raf);
			ro.disconnect();
			io.disconnect();
			removeEventListener('pointermove', onMove);
			document.removeEventListener('pointerleave', onLeave);
		};
	});
</script>

<canvas bind:this={canvas} aria-hidden="true"></canvas>

<style>
	canvas {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		display: block;
		pointer-events: none;
		mask-image: radial-gradient(ellipse 80% 75% at 50% 35%, black 25%, transparent 78%);
	}
</style>
