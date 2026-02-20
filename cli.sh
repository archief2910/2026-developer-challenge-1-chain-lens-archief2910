#!/usr/bin/env bash
set -euo pipefail

###############################################################################
# cli.sh — Bitcoin transaction / block analyzer CLI
###############################################################################

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Build if the native Linux binary doesn't exist
if [[ ! -f "$SCRIPT_DIR/bin/cli" ]]; then
  cd "$SCRIPT_DIR"
  mkdir -p bin
  go build -o bin/cli ./cmd/cli 2>/dev/null || {
    # Fallback: if cli.exe exists, try it (Windows / WSL)
    if [[ -f "$SCRIPT_DIR/bin/cli.exe" ]]; then
      chmod +x "$SCRIPT_DIR/bin/cli.exe" 2>/dev/null || true
      mkdir -p "$SCRIPT_DIR/out"
      exec "$SCRIPT_DIR/bin/cli.exe" "$@"
    fi
    echo '{"ok":false,"error":{"code":"BUILD_ERROR","message":"Failed to build CLI"}}'
    exit 1
  }
  chmod +x bin/cli
fi

# Create output directory
mkdir -p "$SCRIPT_DIR/out"

# Run the CLI
exec "$SCRIPT_DIR/bin/cli" "$@"
