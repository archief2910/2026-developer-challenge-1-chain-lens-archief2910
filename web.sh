#!/usr/bin/env bash
set -euo pipefail

###############################################################################
# web.sh — Bitcoin transaction web visualizer
#
# Starts the web visualizer server.
#
# Behavior:
#   - Reads PORT env var (default: 3000)
#   - Prints the URL (e.g., http://127.0.0.1:3000) to stdout
#   - Keeps running until terminated (CTRL+C / SIGTERM)
#   - Must serve GET /api/health -> 200 { "ok": true }
###############################################################################

PORT="${PORT:-3000}"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

# Build the web server binary if needed
if [[ ! -f bin/web ]] && [[ ! -f bin/web.exe ]]; then
  echo "Building web server..." >&2
  go build -o bin/web ./cmd/web
fi

# Use the appropriate binary name
if [[ -f bin/web.exe ]]; then
  exec env PORT="$PORT" ./bin/web.exe
else
  exec env PORT="$PORT" ./bin/web
fi
