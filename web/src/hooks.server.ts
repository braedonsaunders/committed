import type { HandleFetch } from '@sveltejs/kit';

// On-demand pages read the site data from the CDN. Preview deployments sit behind Vercel's
// login wall, so pass the automation bypass secret along when the project has one.
export const handleFetch: HandleFetch = async ({ event, request, fetch }) => {
	const secret = process.env.VERCEL_AUTOMATION_BYPASS_SECRET;
	if (secret && new URL(request.url).origin === event.url.origin) request.headers.set('x-vercel-protection-bypass', secret);
	return fetch(request);
};
