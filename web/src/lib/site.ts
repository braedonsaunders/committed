// Canonical origin. Set VITE_SITE_URL in Vercel once the domain is live.
export const SITE_URL = (import.meta.env.VITE_SITE_URL || 'https://committed.top').replace(/\/$/, '');
export const SITE_NAME = 'committed';
export const abs = (path: string) => SITE_URL + (path.startsWith('/') ? path : `/${path}`);
