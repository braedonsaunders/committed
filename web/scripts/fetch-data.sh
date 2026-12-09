#!/usr/bin/env bash
# On Vercel's build: fetch the site data the collect workflow published.
# web/data.json (committed by that workflow) names a gzipped tarball of
# static/data on the repo's site-data release. Data never goes through git;
# the commit is only the pointer, and it's what makes Vercel build.
# Locally (no VERCEL env) this does nothing: use scripts/assemble.mjs.
set -euo pipefail
cd "$(dirname "$0")/.."
[ "${VERCEL:-}" = 1 ] || exit 0
url=$(node -p "require('./data.json').url")
echo "fetching $url"
rm -rf static/data
mkdir -p static
curl -fsSL --retry 5 --retry-all-errors "$url" | tar -xzf - -C static
echo "site data: $(find static/data -type f | wc -l | tr -d ' ') files"
