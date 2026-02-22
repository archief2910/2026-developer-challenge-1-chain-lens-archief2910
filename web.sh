#!/usr/bin/env bash

###############################################################################
# web.sh — Bitcoin transaction web visualizer
#
# Starts the web visualizer server.
#
# Requirements (installed by setup.sh):
#   - Go 1.21+ (for building)
#   - Node.js 18+ (for building)
#   - Built binaries in bin/
#   - Built frontend in frontend/dist
#
# Behavior:
#   - Reads PORT env var (default: 3000)
#   - Prints the URL (e.g. http://127.0.0.1:3000) to stdout
#   - Keeps running until terminated (CTRL+C / SIGTERM)
###############################################################################

PORT="${PORT:-3000}"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

# Run the web server
if [[ -f bin/web ]]; then
    PORT="$PORT" ./bin/web
elif [[ -f bin/web.exe ]]; then
    PORT="$PORT" ./bin/web.exe
else
    echo "Error: bin/web not found. Run setup.sh first."
    exit 1
fi
