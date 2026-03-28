#!/usr/bin/env bash
# teardown.sh — Full cleanup: delete all dev environments + terraform destroy
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

echo "==> [1/3] Deleting all managed dev namespaces..."
NAMESPACES=$(kubectl get namespaces -l devctl.io/managed=true -o jsonpath='{.items[*].metadata.name}' 2>/dev/null || true)
if [ -n "$NAMESPACES" ]; then
  for ns in $NAMESPACES; do
    echo "    Deleting namespace: $ns"
    kubectl delete namespace "$ns" --ignore-not-found
  done
else
  echo "    No managed namespaces found"
fi

echo "==> [2/3] Removing devctl system resources..."
kubectl delete -f "$ROOT_DIR/k8s-manifests/backend/" --ignore-not-found || true
kubectl delete -f "$ROOT_DIR/k8s-manifests/system/" --ignore-not-found || true
kubectl delete namespace devctl-system --ignore-not-found || true

echo "==> [3/3] Destroying Kind cluster via Terraform..."
cd "$ROOT_DIR/terraform"
terraform destroy -auto-approve

echo ""
echo "==> Teardown complete! All resources have been removed."
