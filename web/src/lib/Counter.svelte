<script lang="ts">
	// Renders the real value on the server (what crawlers read), then counts up once hydrated.
	import { Tween } from 'svelte/motion';
	import { cubicOut } from 'svelte/easing';
	import { onMount } from 'svelte';
	import { fmt } from './data';
	import type { MetricKey } from './data';

	let { value, key = undefined, duration = 1200, format = undefined }: { value: number; key?: MetricKey; duration?: number; format?: (n: number) => string } = $props();
	const t = new Tween(value, { duration: () => duration, easing: cubicOut });
	let mounted = false;
	onMount(() => {
		t.set(0, { duration: 0 }).then(() => (t.target = value));
		mounted = true;
	});
	$effect(() => {
		const v = value;
		if (mounted) t.target = v;
	});
</script>

<span class="num">{format ? format(t.current) : fmt(t.current, key)}</span>
