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

LIMIT_MIN=${LIMIT_MIN:-120} # a place that takes longer than this is stuck; it goes back in the queue
collect() { # collect one place; 0 = done or skipped, 1 = failed
  local preset=$1 file="$OUT/${1// /_}.json"
  if [ -f "$file" ] && [ -z "$(find "$file" -mmin +$((MAX_AGE_HOURS * 60)))" ]; then return 0; fi
  # lock per place, so several lanes can run this script side by side
  mkdir "$file.lock" 2>/dev/null || return 0
  echo "=== $preset $(date -u +%H:%M:%S)"
  local ok=1
  if timeout "${LIMIT_MIN}m" "$BIN" --preset "$preset" --output json --workers "$WORKERS" --file "$file.tmp" \
      2> >(grep --line-buffered -E "Collected|Skipping|FAIL|rror|limit|Quitting|failed" | grep --line-buffered -v "Rate limit reached" >&2); then
    mv "$file.tmp" "$file"; ok=0
  else
    echo "FAILED $preset (exit $?), will retry"; rm -f "$file.tmp"
  fi
  rmdir "$file.lock"
  return $ok
}

# failed places go round again after a cool-down, up to three passes
for pass in 1 2 3; do
  failed=()
  for preset in "${presets[@]}"; do collect "$preset" || failed+=("$preset"); done
  [ ${#failed[@]} -eq 0 ] && break
  echo "--- pass $pass: ${#failed[@]} failed, cooling down"
  presets=("${failed[@]}")
  sleep 300
done
