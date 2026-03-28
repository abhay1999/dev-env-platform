#!/usr/bin/env bash
# setup.sh — Full bootstrap: provision Kind cluster + deploy backend
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

echo "==> [1/5] Checking prerequisites..."
for cmd in terraform kubectl docker; do
  if ! command -v "$cmd" &>/dev/null; then
    echo "ERROR: $cmd is not installed or not in PATH"
    exit 1
  fi
done
echo "    Prerequisites OK"

echo "==> [2/5] Provisioning Kind cluster via Terraform..."
cd "$ROOT_DIR/terraform"
terraform init -upgrade
terraform apply -auto-approve
KUBECONFIG_PATH=$(terraform output -raw kubeconfig_path)
export KUBECONFIG="$KUBECONFIG_PATH"
echo "    Cluster ready. KUBECONFIG=$KUBECONFIG"

echo "==> [3/5] Waiting for ingress-nginx to be ready..."
kubectl wait --namespace ingress-nginx \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/component=controller \
  --timeout=120s
echo "    ingress-nginx ready"

echo "==> [4/5] Deploying devctl backend..."
kubectl create namespace devctl-system --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f "$ROOT_DIR/k8s-manifests/backend/"
kubectl apply -f "$ROOT_DIR/k8s-manifests/system/"

echo "    Waiting for backend to be ready..."
kubectl wait --namespace devctl-system \
  --for=condition=ready pod \
  --selector=app=devctl-backend \
  --timeout=120s
echo "    Backend ready"

echo "==> [5/5] Setting up port-forward for local access..."
echo "    Run in a separate terminal to access backend locally:"
echo "    kubectl port-forward -n devctl-system svc/devctl-backend 8080:8080"
echo ""
echo "==> Setup complete!"
echo "    Next steps:"
echo "    1. Install CLI:  ./scripts/install-devctl.sh"
echo "    2. Spin up env:  devctl up --template=mern"
