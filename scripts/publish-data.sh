#!/usr/bin/env bash
# Publishes the site's data and asks Vercel to build with it: assembles data/raw
# into web/static/data, uploads that as a gzipped tarball on the site-data
# release, then commits web/data.json pointing at it. Vercel builds on that push
# (web/scripts/fetch-data.sh downloads the tarball). Keeps the newest 12 tarballs
# so redeploying a recent commit still finds its data.
set -euo pipefail
cd "$(dirname "$0")/.."
# every deploy starts Vercel's caches over and costs a build, so publish at most
# every PUBLISH_EVERY hours (default 6) even though collection runs every two
every=${PUBLISH_EVERY:-6}
if [ -f web/data.json ] && [ "${FORCE_PUBLISH:-}" != 1 ]; then
  last=$(node -p "Date.parse(require('./web/data.json').generated)")
  age_h=$(node -p "Math.floor((Date.now() - $last) / 3600000)")
  if [ "$age_h" -lt "$((every - 1))" ]; then echo "last published ${age_h}h ago; next after ${every}h"; exit 0; fi
fi
REPO=${GITHUB_REPOSITORY:-braedonsaunders/committed}
TAG=site-data
(cd web && node scripts/assemble.mjs && node scripts/world.mjs)
gh release view "$TAG" -R "$REPO" >/dev/null 2>&1 ||
  gh release create "$TAG" -R "$REPO" --prerelease --title "Site data" \
    --notes "The site's assembled data, written by the scheduled collect workflow and fetched by Vercel's build. Not a release of the code."
generated=$(date -u +%Y-%m-%dT%H:%M:%SZ)
name="site-$(date -u +%Y%m%dT%H%M%SZ).tar.gz"
tar -czf "/tmp/$name" -C web/static data
gh release upload "$TAG" -R "$REPO" "/tmp/$name"
rm -f "/tmp/$name"
printf '{\n\t"generated": "%s",\n\t"url": "https://github.com/%s/releases/download/%s/%s"\n}\n' "$generated" "$REPO" "$TAG" "$name" > web/data.json

all=$(gh release view "$TAG" -R "$REPO" --json assets -q '.assets[].name' | grep -E '^site-.*\.tar\.gz$' | sort)
count=$(echo "$all" | grep -c . || true)
if [ "$count" -gt 12 ]; then
  echo "$all" | head -n $((count - 12)) | while read -r old; do gh release delete-asset "$TAG" "$old" -R "$REPO" -y; done
fi

git add web/data.json
git commit -q -m "Site data $generated"
for attempt in 1 2 3; do # someone may have pushed code meanwhile
  git pull -q --rebase origin main && git push -q origin HEAD:main && { echo "published $name"; exit 0; }
  sleep 5
done
exit 1
