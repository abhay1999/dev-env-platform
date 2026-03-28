#!/usr/bin/env bash
# dev.sh — Run backend locally with hot-reload using port-forward for k8s access
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

echo "==> Starting backend in development mode..."
echo "    Make sure your kubeconfig is pointing to the Kind cluster"
echo "    KUBECONFIG: ${KUBECONFIG:-~/.kube/config}"
echo ""

cd "$ROOT_DIR/backend"
go mod tidy
PORT=8080 go run .
