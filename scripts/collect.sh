#!/usr/bin/env bash
# Collects raw per-location data for the site, resumable: a location already
# collected within MAX_AGE_HOURS is skipped. Usage:
#   GITHUB_TOKEN=... scripts/collect.sh [preset ...]     (default: every preset, priority ones first)
# Run it N times in parallel for N lanes; clear stale locks with: rm -rf data/raw/*.lock
set -uo pipefail
cd "$(dirname "$0")/.."
OUT=${OUT:-data/raw}
BIN=${BIN:-./collector}
WORKERS=${WORKERS:-6}
MAX_AGE_HOURS=${MAX_AGE_HOURS:-72}
mkdir -p "$OUT"
[ -x "$BIN" ] || go build -o "$BIN" .

PRIORITY="canada united_states india germany uk japan brazil france australia china netherlands spain italy poland sweden"
if [ $# -gt 0 ]; then
  presets=("$@")
else
  all=$("$BIN" --list-presets | tail -n +2 | cut -d, -f1)
  presets=()
  for p in $PRIORITY; do presets+=("${p//_/ }"); done
  while IFS= read -r p; do
    case " $PRIORITY " in *" ${p// /_} "*) ;; *) presets+=("$p") ;; esac
  done <<< "$all"
fi

for preset in "${presets[@]}"; do
  file="$OUT/${preset// /_}.json"
  if [ -f "$file" ] && [ -z "$(find "$file" -mmin +$((MAX_AGE_HOURS * 60)))" ]; then
    echo "skip $preset (fresh)"; continue
  fi
  # lock per place, so several lanes can run this script side by side
  mkdir "$file.lock" 2>/dev/null || { echo "skip $preset (another lane has it)"; continue; }
  echo "=== $preset $(date -u +%H:%M:%S)"
  if "$BIN" --preset "$preset" --output json --workers "$WORKERS" --file "$file.tmp" 2> >(grep -E "Collected|Skipping|FAIL|rror" >&2); then
    mv "$file.tmp" "$file"
  else
    echo "FAILED $preset"; rm -f "$file.tmp"
  fi
  rmdir "$file.lock"
done
