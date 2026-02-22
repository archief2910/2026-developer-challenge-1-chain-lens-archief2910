#!/usr/bin/env bash
set -euo pipefail

###############################################################################
# setup.sh — Install project dependencies
#
# This script is run once before grading to set up the environment.
# It installs Go, Node.js, and builds all required binaries.
###############################################################################

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

# Decompress block fixtures if not already present
for gz in "$SCRIPT_DIR"/fixtures/blocks/*.dat.gz; do
  dat="${gz%.gz}"
  if [[ -f "$gz" && ! -f "$dat" ]]; then
    echo "Decompressing $(basename "$gz")..."
    gunzip -k "$gz"
  fi
done

# Install Go if not present
REQUIRED_GO="1.23.0"

install_go() {
  echo "Installing Go ${REQUIRED_GO}..."
  local arch
  arch="$(dpkg --print-architecture 2>/dev/null || echo amd64)"
  local tarball="go${REQUIRED_GO}.linux-${arch}.tar.gz"
  local url="https://go.dev/dl/${tarball}"

  curl -fsSL "$url" -o "/tmp/${tarball}"
  sudo rm -rf /usr/local/go
  sudo tar -C /usr/local -xzf "/tmp/${tarball}"
  rm -f "/tmp/${tarball}"
  export PATH="/usr/local/go/bin:$PATH"
  echo "Go $(go version) installed"
}

if command -v go &>/dev/null; then
  echo "Found $(go version)"
else
  install_go
fi

# Ensure PATH includes Go
export PATH="/usr/local/go/bin:$PATH"

# Install Node.js if not present
REQUIRED_NODE="18.0.0"

install_node() {
  echo "Installing Node.js ${REQUIRED_NODE}..."
  local arch
  arch="$(dpkg --print-architecture 2>/dev/null || echo x64)"
  local tarball="node-v${REQUIRED_NODE}-linux-${arch}.tar.xz"
  local url="https://nodejs.org/dist/v${REQUIRED_NODE}/${tarball}"

  curl -fsSL "$url" -o "/tmp/${tarball}"
  sudo tar -C /usr/local --strip-components=1 -xJf "/tmp/${tarball}"
  rm -f "/tmp/${tarball}"
  echo "Node.js $(node --version) installed"
}

if command -v node &>/dev/null; then
  echo "Found Node.js $(node --version)"
else
  install_node
fi

# Build directories
mkdir -p bin

# Build CLI
echo "Building CLI..."
go mod tidy
go build -o bin/cli ./cmd/cli
chmod +x bin/cli

# Build web server
echo "Building web server..."
go build -o bin/web ./cmd/web
chmod +x bin/web

# Install frontend dependencies
echo "Installing frontend dependencies..."
cd frontend
npm install
cd "$SCRIPT_DIR"

# Build frontend
echo "Building frontend..."
cd frontend
npm run build
cd "$SCRIPT_DIR"

echo "Setup complete"
