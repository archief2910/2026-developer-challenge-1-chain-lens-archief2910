#!/usr/bin/env bash
set -euo pipefail

###############################################################################
# cli.sh — Bitcoin transaction / block analyzer CLI
###############################################################################

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Build if binary doesn't exist or is stale
if [[ ! -f "$SCRIPT_DIR/bin/cli" && ! -f "$SCRIPT_DIR/bin/cli.exe" ]]; then
  cd "$SCRIPT_DIR"
  go build -o bin/cli ./cmd/cli 2>/dev/null || go build -o bin/cli.exe ./cmd/cli 2>/dev/null || {
    echo '{"ok":false,"error":{"code":"BUILD_ERROR","message":"Failed to build CLI"}}' 
    exit 1
  }
fi

# Create output directory
mkdir -p "$SCRIPT_DIR/out"

# Run the CLI
if [[ -f "$SCRIPT_DIR/bin/cli.exe" ]]; then
  exec "$SCRIPT_DIR/bin/cli.exe" "$@"
elif [[ -f "$SCRIPT_DIR/bin/cli" ]]; then
  exec "$SCRIPT_DIR/bin/cli" "$@"
fi
