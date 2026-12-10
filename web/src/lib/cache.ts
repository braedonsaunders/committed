// On-demand pages and cards are cached by Vercel's CDN for six hours, then served
// stale while one request re-renders. Plain CDN caching rather than ISR: ISR bills
// every write of every page (per 8 KB), and each deploy starts that cache over.
export const cdnCache = {
	'cache-control': 'public, max-age=300',
	'vercel-cdn-cache-control': 'max-age=21600, stale-while-revalidate=86400'
};
