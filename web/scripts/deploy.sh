#!/usr/bin/env bash
# Publishes the site with whatever real data has been collected so far.
#   scripts/deploy.sh            assemble data/raw -> static/data, build, deploy to production
#   scripts/deploy.sh --preview  same, but a preview deployment
# Data never goes through git: it is built here and uploaded as a prebuilt deployment.
set -euo pipefail
cd "$(dirname "$0")/.."
target=--prod; [ "${1:-}" = "--preview" ] && target=
# in CI: VERCEL_TOKEN plus VERCEL_ORG_ID / VERCEL_PROJECT_ID stand in for a vercel login and .vercel/project.json
auth=(); [ -n "${VERCEL_TOKEN:-}" ] && auth=(--token "$VERCEL_TOKEN")
node scripts/assemble.mjs
node scripts/world.mjs
pnpm build

# Vercel's file store can hold a bad entry for a hash: it treats the file as
# uploaded, stores nothing and then fails with "Missing files". A trailing
# newline gives those files new bytes (still the same JSON), so retry with that.
for attempt in 1 2 3; do
  if out=$(vercel deploy --prebuilt $target --yes --debug ${auth[@]+"${auth[@]}"} 2>&1); then
    echo "$out" | grep -oE 'https://[a-z0-9-]+\.vercel\.app' | tail -1
    exit 0
  fi
  missing=$(echo "$out" | grep -oE '"missing":\[[^]]*\]' | tail -1 | grep -oE '[0-9a-f]{40}' || true)
  if [ -z "$missing" ]; then
    echo "$out" | grep -vE '^\[client-debug\]|^> \[debug\]' | tail -20
    exit 1
  fi
  echo "Vercel refused $(echo "$missing" | wc -l | tr -d ' ') file(s); giving them new bytes and retrying"
  find .vercel/output/static -type f -exec shasum {} + | while read -r sum file; do
    if echo "$missing" | grep -qx "$sum"; then printf '\n' >> "$file"; fi
  done
done
exit 1
