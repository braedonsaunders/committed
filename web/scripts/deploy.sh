#!/usr/bin/env bash
# Publishes the site with whatever real data has been collected so far.
#   scripts/deploy.sh            assemble data/raw -> static/data, build, deploy to production
#   scripts/deploy.sh --preview  same, but a preview deployment
# Data never goes through git: it is built here and uploaded as a prebuilt deployment.
set -euo pipefail
cd "$(dirname "$0")/.."
target=--prod; [ "${1:-}" = "--preview" ] && target=
node scripts/assemble.mjs
node scripts/world.mjs
pnpm build
vercel deploy --prebuilt $target --yes
