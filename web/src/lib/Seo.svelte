<script lang="ts">
	import { SITE_NAME, abs } from './site';

	let {
		title,
		description,
		path,
		image = '/og/home.png',
		noindex = false,
		type = 'website',
		jsonld = []
	}: { title: string; description: string; path: string; image?: string; noindex?: boolean; type?: string; jsonld?: object[] } = $props();

	const ld = $derived(jsonld.map((x) => JSON.stringify(x).replace(/</g, '\\u003c')));
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={abs(path)} />
	<meta name="robots" content={noindex ? 'noindex, follow' : 'index, follow, max-image-preview:large, max-snippet:-1'} />
	<meta property="og:site_name" content={SITE_NAME} />
	<meta property="og:type" content={type} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={abs(path)} />
	<meta property="og:image" content={abs(image)} />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta property="og:locale" content="en_US" />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
	<meta name="twitter:image" content={abs(image)} />
	{#each ld as json}
		{@html `<script type="application/ld+json">${json}</script>`}
	{/each}
</svelte:head>
