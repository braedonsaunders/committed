#!/usr/bin/env bash
# Keeps every place fresh: one paced stream of GitHub requests, users stored as
# month buckets in data/store, place files written to data/raw for the site.
# Usage: GITHUB_TOKEN=... scripts/daemon.sh [--places a,b] [--once]
# Log: $LOG (default ~/.scratch/tmp/committed/daemon.log). Stop with: pkill -f "collector --daemon"
set -euo pipefail
cd "$(dirname "$0")/.."
LOG=${LOG:-$HOME/.scratch/tmp/committed/daemon.log}
mkdir -p "$(dirname "$LOG")"
go build -o ./collector .
if pgrep -f "collector --daemon" >/dev/null; then echo "already running"; exit 1; fi
nohup ./collector --daemon "$@" >> "$LOG" 2>&1 &
echo "daemon $! logging to $LOG"
