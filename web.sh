#!/usr/bin/env bash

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

# Find Go - check various methods
find_go() {
    # Try command -v first
    if command -v go &>/dev/null; then
        echo "go"
        return 0
    fi
    # Try Windows path from WSL
    if [[ -f /mnt/c/Users/archi/scoop/shims/go.exe ]]; then
        echo "/mnt/c/Users/archi/scoop/shims/go.exe"
        return 0
    fi
    # Try direct windows path
    if [[ -f C:/Users/archi/scoop/shims/go.exe ]]; then
        echo "C:/Users/archi/scoop/shims/go.exe"
        return 0
    fi
    return 1
}

# Find Node - check various methods
find_node() {
    # Try command -v first
    if command -v node &>/dev/null; then
        echo "node"
        return 0
    fi
    # Try Windows path from WSL
    if [[ -f /mnt/c/Users/archi/scoop/shims/node.exe ]]; then
        echo "/mnt/c/Users/archi/scoop/shims/node.exe"
        return 0
    fi
    # Try direct windows path
    if [[ -f C:/Users/archi/scoop/shims/node.exe ]]; then
        echo "C:/Users/archi/scoop/shims/node.exe"
        return 0
    fi
    return 1
}

# Build the web server binary if needed
if [[ ! -f bin/web ]] && [[ ! -f bin/web.exe ]]; then
    echo "Building web server..."
    GO_CMD=$(find_go) || { echo "Error: go not found"; exit 1; }
    $GO_CMD build -o bin/web ./cmd/web
fi

# Build frontend if needed
if [[ ! -d frontend/dist ]]; then
    echo "Building frontend..."
    cd frontend
    NODE_CMD=$(find_node) || { echo "Error: node not found"; exit 1; }
    $NODE_CMD node_modules/vite/bin/vite.js build
    cd "$SCRIPT_DIR"
fi

# Use the appropriate binary name and run
if [[ -f bin/web.exe ]]; then
    PORT="$PORT" ./bin/web.exe
elif [[ -f bin/web ]]; then
    PORT="$PORT" ./bin/web
else
    echo "Error: no web binary found"
    exit 1
fi
