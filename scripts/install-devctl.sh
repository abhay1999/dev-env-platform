#!/usr/bin/env bash
# install-devctl.sh — Build the CLI and install to /usr/local/bin
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"
CLI_DIR="$ROOT_DIR/cli"

echo "==> Building devctl CLI..."
cd "$CLI_DIR"
go mod tidy
make build

echo "==> Installing devctl to /usr/local/bin..."
sudo cp devctl /usr/local/bin/devctl
sudo chmod +x /usr/local/bin/devctl

echo "==> Installed!"
devctl version
