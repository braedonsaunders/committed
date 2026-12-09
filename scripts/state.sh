#!/usr/bin/env bash
# Moves the collector's state (data/store: every user's month buckets, the cohorts
# and the failure backoffs) between scheduled runs, as assets on a GitHub release.
# It is all public GitHub data, the same the site shows.
#   scripts/state.sh pull   download the newest snapshot into data/store
#   scripts/state.sh push   upload data/store as a new snapshot, keep the newest 3
# Needs GH_TOKEN (or a gh login) with contents:write on the repo.
set -euo pipefail
cd "$(dirname "$0")/.."
REPO=${GITHUB_REPOSITORY:-braedonsaunders/committed}
TAG=collector-state
MARK=data/.state-users # how many users the pulled snapshot held, so a broken run can't replace it

users() { find data/store/users -name '*.json' 2>/dev/null | wc -l | tr -d ' '; }
snapshots() { gh release view "$TAG" -R "$REPO" --json assets -q '.assets[].name' 2>/dev/null | grep -E '^state-.*\.tar\.zst$' | sort; }

case "${1:-}" in
pull)
  latest=$(snapshots | tail -1 || true)
  mkdir -p data
  if [ -z "$latest" ]; then
    echo "no snapshot yet: starting from nothing"
    echo 0 > "$MARK"
    exit 0
  fi
  gh release download "$TAG" -R "$REPO" -p "$latest" -O - | zstd -dc | tar -xf - -C data
  users > "$MARK"
  echo "pulled $latest: $(cat "$MARK") users"
  ;;
push)
  have=$(users)
  had=$(cat "$MARK" 2>/dev/null || echo 0)
  if [ "$have" -eq 0 ] || [ "$have" -lt $((had * 9 / 10)) ]; then
    echo "refusing to push: store has $have users, the snapshot it came from had $had" >&2
    exit 1
  fi
  gh release view "$TAG" -R "$REPO" >/dev/null 2>&1 ||
    gh release create "$TAG" -R "$REPO" --prerelease --title "Collector state" \
      --notes "Snapshots of the collector's store, written by the scheduled collect workflow. Not a release of the code."
  name="state-$(date -u +%Y%m%dT%H%M%SZ).tar.zst"
  tar -cf - -C data store | zstd -q -T0 -10 -o "/tmp/$name"
  gh release upload "$TAG" -R "$REPO" "/tmp/$name"
  rm -f "/tmp/$name"
  echo "pushed $name: $have users"
  all=$(snapshots)
  count=$(echo "$all" | grep -c . || true)
  if [ "$count" -gt 3 ]; then
    echo "$all" | head -n $((count - 3)) | while read -r old; do gh release delete-asset "$TAG" "$old" -R "$REPO" -y; done
  fi
  ;;
*)
  echo "usage: $0 pull|push" >&2
  exit 2
  ;;
esac
