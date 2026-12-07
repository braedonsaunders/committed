<script lang="ts">
	import { Tween } from 'svelte/motion';
	import { cubicOut } from 'svelte/easing';
	import { fmt } from './data';
	import type { MetricKey } from './data';

	let { value, key = undefined, duration = 1200, format = undefined }: { value: number; key?: MetricKey; duration?: number; format?: (n: number) => string } = $props();
	const t = new Tween(0, { duration: () => duration, easing: cubicOut });
	$effect(() => {
		t.target = value;
	});
</script>

<span class="num">{format ? format(t.current) : fmt(t.current, key)}</span>
