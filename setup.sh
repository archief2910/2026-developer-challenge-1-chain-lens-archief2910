#!/usr/bin/env bash
set -euo pipefail

###############################################################################
# setup.sh — Install project dependencies
#
# Add your install commands below (e.g., npm install, pip install, cargo build).
# This script is run once before grading to set up the environment.
###############################################################################

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

# Decompress block fixtures if not already present
for gz in "$SCRIPT_DIR"/fixtures/blocks/*.dat.gz; do
  dat="${gz%.gz}"
  if [[ ! -f "$dat" ]]; then
    echo "Decompressing $(basename "$gz")..."
    gunzip -k "$gz"
  fi
done

# Ensure Go is available — install if missing or too old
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

# Build the CLI binary for the current platform (Linux on CI)
echo "Building CLI binary..."
cd "$SCRIPT_DIR"
mkdir -p bin

# Remove any pre-existing Windows binary to avoid confusion
rm -f bin/cli.exe 2>/dev/null || true

# Ensure go.mod is tidy (required when runner Go version differs from go.mod)
go mod tidy

go build -o bin/cli ./cmd/cli
chmod +x bin/cli
echo "CLI binary built successfully: bin/cli"

echo "Setup complete"
