<script lang="ts">
	import { onMount } from 'svelte';

	export type WorldCountry = { slug: string; name: string; flag: string; devs: number; commits: number; merged: number; reviews: number; lat: number; lon: number; mapped: boolean };
	export type Arc = { a: number; b: number; w: number };

	let {
		countries,
		dots,
		arcs,
		lit = null,
		focus = null,
		hovered = $bindable(-1),
		zoom = $bindable(1),
		offsetX = 0,
		offsetY = 0,
		labels = [],
		pulse = [],
		spin = true,
		onpick
	}: {
		countries: WorldCountry[];
		dots: number[];
		arcs: Arc[];
		lit?: Set<number> | null;
		focus?: { lat: number; lon: number; at: number } | null;
		hovered?: number;
		zoom?: number;
		offsetX?: number;
		offsetY?: number;
		labels?: number[];
		pulse?: number[];
		spin?: boolean;
		onpick?: (ci: number) => void;
	} = $props();

	let canvas: HTMLCanvasElement;
	let wrap: HTMLDivElement;
	let tip = $state<{ x: number; y: number } | null>(null);

	const RAD = Math.PI / 180;
	const vec = (lat: number, lon: number): [number, number, number] => {
		const p = lat * RAD, l = lon * RAD;
		return [Math.cos(p) * Math.sin(l), Math.sin(p), Math.cos(p) * Math.cos(l)];
	};

	// country shading: five contribution-graph greens by total commits (log scale)
	const LEVELS = ['#c9eedb', '#94dfba', '#4fca8f', '#16a96b', '#0b7a4c'];
	const level = $derived.by(() => {
		const logs = countries.map((c) => Math.log10(Math.max(1, c.commits)));
		const lo = Math.min(...logs), hi = Math.max(...logs);
		return logs.map((v) => Math.min(4, Math.floor(((v - lo) / Math.max(0.001, hi - lo)) * 4.999)));
	});

	// land cells in world space, once
	const cells = $derived.by(() => {
		const out: { v: [number, number, number]; ci: number }[] = [];
		for (let i = 0; i < dots.length; i += 3) out.push({ v: vec(dots[i], dots[i + 1]), ci: dots[i + 2] });
		return out;
	});
	const pointCountries = $derived(countries.map((c, i) => ({ c, i })).filter(({ c, i }) => c.mapped && !cells.some((d) => d.ci === i)));

	// great-circle arcs, lifted off the surface in the middle
	const SEG = 44;
	const paths = $derived.by(() => {
		const wmax = Math.max(1, ...arcs.map((a) => a.w));
		return arcs
			.filter((a) => countries[a.a]?.mapped && countries[a.b]?.mapped)
			.map((a, k) => {
				const p = vec(countries[a.a].lat, countries[a.a].lon), q = vec(countries[a.b].lat, countries[a.b].lon);
				const dot = Math.min(1, Math.max(-1, p[0] * q[0] + p[1] * q[1] + p[2] * q[2]));
				const om = Math.acos(dot), so = Math.sin(om) || 1;
				const lift = 0.025 + 0.16 * (om / Math.PI);
				const pts: [number, number, number, number][] = [];
				for (let s = 0; s <= SEG; s++) {
					const t = s / SEG, ka = Math.sin((1 - t) * om) / so, kb = Math.sin(t * om) / so;
					pts.push([p[0] * ka + q[0] * kb, p[1] * ka + q[1] * kb, p[2] * ka + q[2] * kb, 1 + lift * Math.sin(Math.PI * t)]);
				}
				const strength = Math.sqrt(a.w / wmax);
				return { ...a, pts, strength, seed: (k * 0.618) % 1, n: strength > 0.5 ? 3 : strength > 0.2 ? 2 : 1 };
			});
	});

	// view
	let cLat = 22, cLon = 10;
	let target: { lat: number; lon: number } | null = null;
	let dragging = false, lastX = 0, lastY = 0, idleUntil = 0;
	let born = 0;

	$effect(() => {
		if (focus) {
			target = { lat: Math.max(-50, Math.min(55, focus.lat)), lon: focus.lon };
			idleUntil = performance.now() + 6000;
		}
	});

	const radius = (w: number, h: number) => Math.min(w * 0.42, h * 0.4) * zoom;
	let view = { cx: 0, cy: 0, R: 1 };

	// last frame's screen positions, for hit testing
	let hitCells: { x: number; y: number; ci: number }[] = [];
	let hitPoints: { x: number; y: number; ci: number }[] = [];

	onMount(() => {
		const ctx = canvas.getContext('2d')!;
		let raf = 0, w = 0, h = 0, dpr = 1, last = performance.now();
		born = last;
		const resize = () => {
			dpr = Math.min(2, window.devicePixelRatio || 1);
			w = wrap.clientWidth;
			h = wrap.clientHeight;
			canvas.width = w * dpr;
			canvas.height = h * dpr;
			canvas.style.width = w + 'px';
			canvas.style.height = h + 'px';
		};
		const ro = new ResizeObserver(resize);
		ro.observe(wrap);
		resize();

		const frame = (now: number) => {
			const dt = Math.min(50, now - last);
			last = now;
			if (target) {
				let dl = ((target.lon - cLon + 540) % 360) - 180;
				cLon += dl * 0.07;
				cLat += (target.lat - cLat) * 0.07;
				if (Math.abs(dl) < 0.05 && Math.abs(target.lat - cLat) < 0.05) target = null;
			} else if (spin && !dragging && now > idleUntil) cLon += dt * 0.0045;

			const intro = Math.min(1, (now - born) / 1400);
			const ease = 1 - Math.pow(1 - intro, 3);
			const R = radius(w, h) * (0.92 + 0.08 * ease);
			const cx = w / 2 + offsetX, cy = h / 2 + offsetY;
			view = { cx, cy, R };
			const sl = Math.sin(cLon * RAD), cl = Math.cos(cLon * RAD), st = Math.sin(cLat * RAD), ct = Math.cos(cLat * RAD);
			const rot = (v: [number, number, number] | number[]) => {
				const x = v[0] * cl - v[2] * sl;
				const z1 = v[0] * sl + v[2] * cl;
				return [x, v[1] * ct - z1 * st, v[1] * st + z1 * ct];
			};

			ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
			ctx.clearRect(0, 0, w, h);
			ctx.globalAlpha = ease;

			// ground shadow, atmosphere, sphere
			let g = ctx.createRadialGradient(cx, cy + R * 1.04, 0, cx, cy + R * 1.04, R * 0.9);
			g.addColorStop(0, 'rgba(15,40,30,0.10)');
			g.addColorStop(1, 'rgba(15,40,30,0)');
			ctx.fillStyle = g;
			ctx.beginPath();
			ctx.ellipse(cx, cy + R * 1.04, R * 0.85, R * 0.12, 0, 0, Math.PI * 2);
			ctx.fill();
			g = ctx.createRadialGradient(cx, cy, R * 0.96, cx, cy, R * 1.18);
			g.addColorStop(0, 'rgba(16,185,129,0.14)');
			g.addColorStop(1, 'rgba(16,185,129,0)');
			ctx.fillStyle = g;
			ctx.beginPath();
			ctx.arc(cx, cy, R * 1.18, 0, Math.PI * 2);
			ctx.fill();
			g = ctx.createRadialGradient(cx - R * 0.35, cy - R * 0.4, R * 0.1, cx, cy, R);
			g.addColorStop(0, '#ffffff');
			g.addColorStop(0.7, '#f4f6f2');
			g.addColorStop(1, '#e6ebe5');
			ctx.fillStyle = g;
			ctx.beginPath();
			ctx.arc(cx, cy, R, 0, Math.PI * 2);
			ctx.fill();
			ctx.strokeStyle = 'rgba(15,20,30,0.06)';
			ctx.lineWidth = 1;
			ctx.stroke();

			// land cells
			const size = R * 1.5 * RAD * 0.78;
			hitCells = [];
			for (const d of cells) {
				const [x, y, z] = rot(d.v);
				if (z <= 0.02) continue;
				const sx = cx + x * R, sy = cy - y * R;
				const s = size * (0.35 + 0.65 * z);
				const on = d.ci >= 0;
				const dim = lit && !(on && lit.has(d.ci));
				ctx.globalAlpha = ease * (0.25 + 0.75 * z) * (dim ? 0.35 : 1);
				ctx.fillStyle = on ? (hovered === d.ci ? '#065f3b' : LEVELS[level[d.ci]]) : 'rgba(15,20,30,0.13)';
				ctx.fillRect(sx - s / 2, sy - s / 2, s, s);
				if (on) hitCells.push({ x: sx, y: sy, ci: d.ci });
			}
			// tiny places as rings
			hitPoints = [];
			for (const { c, i } of pointCountries) {
				const [x, y, z] = rot(vec(c.lat, c.lon));
				if (z <= 0) continue;
				const sx = cx + x * R, sy = cy - y * R;
				ctx.globalAlpha = ease * (lit && !lit.has(i) ? 0.35 : 1);
				ctx.fillStyle = LEVELS[level[i]];
				ctx.strokeStyle = hovered === i ? '#065f3b' : '#0b7a4c';
				ctx.lineWidth = 1.5;
				ctx.beginPath();
				ctx.arc(sx, sy, 3.6, 0, Math.PI * 2);
				ctx.fill();
				ctx.stroke();
				hitPoints.push({ x: sx, y: sy, ci: i });
			}

			// arcs and the commits flowing along them
			const grow = Math.min(1, Math.max(0, (now - born - 500) / 1600));
			ctx.lineCap = 'round';
			for (const p of paths) {
				const scr = p.pts.map((v) => {
					const [x, y, z] = rot(v);
					const r = v[3];
					return { x: cx + x * R * r, y: cy - y * R * r, z, vis: z > -0.02 };
				});
				const upto = Math.floor(SEG * Math.min(1, grow * 1.4 - p.seed * 0.4));
				if (upto <= 0) continue;
				const hot = hovered >= 0 && (p.a === hovered || p.b === hovered);
				const few = paths.length < 60; // a focused view: fewer, bolder arcs
				const alpha = (hot ? 0.95 : (few ? 0.45 : 0.22) + 0.5 * p.strength) * ease;
				ctx.strokeStyle = hot ? '#0b7a4c' : '#10b981';
				ctx.lineWidth = hot ? 2.4 : (few ? 1.2 : 0.6) + 2 * p.strength;
				// the solid part in one path; near the horizon, segment by segment so it fades out
				const FADE = 0.28;
				ctx.globalAlpha = alpha;
				ctx.beginPath();
				let pen = false;
				for (let s = 0; s <= upto; s++) {
					const q = scr[s];
					if (q.z < FADE) { pen = false; continue; }
					if (pen) ctx.lineTo(q.x, q.y);
					else { ctx.moveTo(q.x, q.y); pen = true; }
				}
				ctx.stroke();
				for (let s = 1; s <= upto; s++) {
					const a = scr[s - 1], b = scr[s];
					const zm = Math.min(a.z, b.z);
					if (zm >= FADE || Math.max(a.z, b.z) <= 0) continue;
					ctx.globalAlpha = alpha * Math.max(0, Math.min(1, (a.z + b.z) / 2 / FADE)) ** 1.5;
					ctx.beginPath();
					ctx.moveTo(a.x, a.y);
					ctx.lineTo(b.x, b.y);
					ctx.stroke();
				}
				if (upto < SEG) continue;
				for (let k = 0; k < p.n; k++) {
					const t = (now * (0.00009 + 0.00006 * p.strength) + p.seed + k / p.n) % 1;
					const f = t * SEG, i0 = Math.floor(f), i1 = Math.min(SEG, i0 + 1), u = f - i0;
					const a = scr[i0], b = scr[i1];
					if (a.z <= 0 || b.z <= 0) continue;
					const x = a.x + (b.x - a.x) * u, y = a.y + (b.y - a.y) * u;
					const fade = Math.sin(Math.PI * t) * Math.min(1, Math.min(a.z, b.z) / FADE);
					ctx.globalAlpha = ease * fade * 0.22;
					ctx.fillStyle = '#10b981';
					ctx.beginPath();
					ctx.arc(x, y, 6 + 3 * p.strength, 0, Math.PI * 2);
					ctx.fill();
					ctx.globalAlpha = ease * fade;
					ctx.fillStyle = '#0b7a4c';
					ctx.beginPath();
					ctx.arc(x, y, 2.2 + 1 * p.strength, 0, Math.PI * 2);
					ctx.fill();
					ctx.fillStyle = '#ffffff';
					ctx.beginPath();
					ctx.arc(x, y, 1 + 0.5 * p.strength, 0, Math.PI * 2);
					ctx.fill();
				}
			}
			// a pulse on the hub of the selection
			for (const ci of pulse) {
				const c = countries[ci];
				if (!c?.mapped) continue;
				const [x, y, z] = rot(vec(c.lat, c.lon));
				if (z <= 0) continue;
				const sx = cx + x * R, sy = cy - y * R;
				for (let k = 0; k < 2; k++) {
					const t = ((now / 1800 + k / 2) % 1);
					ctx.globalAlpha = ease * (1 - t) * 0.5;
					ctx.strokeStyle = '#10b981';
					ctx.lineWidth = 1.5;
					ctx.beginPath();
					ctx.arc(sx, sy, 4 + t * 26, 0, Math.PI * 2);
					ctx.stroke();
				}
			}

			// name labels for the countries in focus, most important first, never overlapping
			if (labels.length) {
				ctx.font = '600 11.5px Geist, ui-sans-serif, system-ui, sans-serif';
				ctx.textBaseline = 'middle';
				const placed: [number, number, number, number][] = [];
				for (const ci of labels.slice(0, 40)) {
					const c = countries[ci];
					if (!c?.mapped) continue;
					const [x, y, z] = rot(vec(c.lat, c.lon));
					if (z <= 0.12) continue;
					const sx = cx + x * R, sy = cy - y * R;
					const text = c.name;
					const tw = ctx.measureText(text).width;
					const bw = tw + 16, bh = 22;
					// try upper-right, upper-left, lower-right, lower-left before giving up
					const spot = [[8, -22], [-8 - bw, -22], [8, 0], [-8 - bw, 0]]
						.map(([dx, dy]) => [sx + dx, sy + dy] as [number, number])
						.find(([bx, by]) => bx > 4 && bx + bw < w - 4 && by > 4 && by + bh < h - 4 &&
							!placed.some(([px, py, pw, ph]) => bx < px + pw + 4 && bx + bw + 4 > px && by < py + ph + 3 && by + bh + 3 > py));
					if (!spot) continue;
					const [bx, by] = spot;
					placed.push([bx, by, bw, bh]);
					ctx.globalAlpha = ease * Math.min(1, z * 2.5);
					ctx.strokeStyle = 'rgba(15,20,30,0.18)';
					ctx.lineWidth = 1;
					ctx.beginPath();
					ctx.moveTo(sx, sy);
					ctx.lineTo(bx < sx ? bx + bw : bx, by + bh / 2);
					ctx.stroke();
					ctx.fillStyle = 'rgba(255,255,255,0.94)';
					ctx.beginPath();
					ctx.roundRect(bx, by, bw, bh, 11);
					ctx.fill();
					ctx.strokeStyle = ci === hovered ? 'rgba(16,185,129,0.6)' : 'rgba(15,20,30,0.08)';
					ctx.stroke();
					ctx.fillStyle = '#0d0f14';
					ctx.fillText(text, bx + 8, by + bh / 2 + 0.5);
				}
			}
			ctx.globalAlpha = 1;
			raf = requestAnimationFrame(frame);
		};
		raf = requestAnimationFrame(frame);
		return () => {
			cancelAnimationFrame(raf);
			ro.disconnect();
		};
	});

	function hit(x: number, y: number): number {
		let best = -1, bd = 14 * 14;
		for (const p of hitPoints) {
			const d = (p.x - x) ** 2 + (p.y - y) ** 2;
			if (d < bd) (bd = d), (best = p.ci);
		}
		if (best >= 0) return best;
		bd = 7 * 7;
		for (const p of hitCells) {
			const d = (p.x - x) ** 2 + (p.y - y) ** 2;
			if (d < bd) (bd = d), (best = p.ci);
		}
		return best;
	}
	let downAt = { x: 0, y: 0 };
	const pointers = new Map<number, { x: number; y: number }>();
	let pinch: { d: number; z: number } | null = null;
	const clampZoom = (z: number) => Math.max(0.8, Math.min(3.2, z));
	function down(e: PointerEvent) {
		pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
		canvas.setPointerCapture(e.pointerId);
		if (pointers.size === 2) {
			const [a, b] = [...pointers.values()];
			pinch = { d: Math.hypot(a.x - b.x, a.y - b.y), z: zoom };
			dragging = false;
			return;
		}
		dragging = true;
		target = null;
		lastX = downAt.x = e.clientX;
		lastY = downAt.y = e.clientY;
	}
	function move(e: PointerEvent) {
		const r = canvas.getBoundingClientRect();
		if (pointers.has(e.pointerId)) pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
		if (pinch && pointers.size === 2) {
			const [a, b] = [...pointers.values()];
			zoom = clampZoom((pinch.z * Math.hypot(a.x - b.x, a.y - b.y)) / pinch.d);
			return;
		}
		if (dragging) {
			const k = 57 / view.R;
			cLon -= (e.clientX - lastX) * k;
			cLat = Math.max(-60, Math.min(70, cLat + (e.clientY - lastY) * k));
			lastX = e.clientX;
			lastY = e.clientY;
			idleUntil = performance.now() + 4000;
		}
		const x = e.clientX - r.left, y = e.clientY - r.top;
		hovered = hit(x, y);
		tip = hovered >= 0 && !dragging ? { x, y } : null;
	}
	function up(e: PointerEvent) {
		pointers.delete(e.pointerId);
		if (pinch) {
			if (pointers.size < 2) pinch = null;
			return;
		}
		dragging = false;
		if (Math.hypot(e.clientX - downAt.x, e.clientY - downAt.y) < 5) {
			const r = canvas.getBoundingClientRect();
			onpick?.(hit(e.clientX - r.left, e.clientY - r.top));
		}
	}
	// wheel zooms (non-passive, so the page doesn't scroll underneath)
	$effect(() => {
		const onWheel = (e: WheelEvent) => {
			e.preventDefault();
			zoom = clampZoom(zoom * Math.exp(-e.deltaY * 0.0016));
			idleUntil = performance.now() + 4000;
		};
		canvas.addEventListener('wheel', onWheel, { passive: false });
		return () => canvas.removeEventListener('wheel', onWheel);
	});
	const nf = (n: number) => (n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1e4 ? Math.round(n / 1e3) + 'k' : n.toLocaleString('en-US'));
</script>

<div class="globe" bind:this={wrap}>
	<canvas
		bind:this={canvas}
		onpointerdown={down}
		onpointermove={move}
		onpointerup={up}
		onpointercancel={up}
		onpointerleave={() => ((hovered = -1), (tip = null))}
		class:grab={hovered < 0}
		aria-label="Globe of countries linked by the repositories they build together"
	></canvas>
	{#if tip && hovered >= 0}
		{@const c = countries[hovered]}
		<div class="tip" style="left:{tip.x}px; top:{tip.y}px">
			<strong>{c.flag} {c.name}</strong>
			<span class="num">{nf(c.commits)} commits · {nf(c.merged)} merged PRs</span>
		</div>
	{/if}
</div>

<style>
	.globe {
		position: relative;
		width: 100%;
		height: 100%;
	}
	canvas {
		display: block;
		touch-action: none;
		cursor: pointer;
	}
	canvas.grab {
		cursor: grab;
	}
	canvas.grab:active {
		cursor: grabbing;
	}
	.tip {
		position: absolute;
		transform: translate(14px, -50%);
		pointer-events: none;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 8px 12px;
		border-radius: 10px;
		background: rgba(255, 255, 255, 0.94);
		border: 1px solid var(--line);
		box-shadow: 0 12px 30px -12px rgba(15, 20, 30, 0.25);
		backdrop-filter: blur(10px);
		font-size: 13px;
		white-space: nowrap;
	}
	.tip span {
		color: var(--dim);
		font-size: 12px;
	}
</style>
