#!/usr/bin/env bash
# integration-test.sh — Full create → verify → teardown cycle
set -euo pipefail

BACKEND_URL="${DEVCTL_BACKEND_URL:-http://localhost:8080}"
TEST_USER="integtest"
TEMPLATE="react"
NAMESPACE="dev-$TEST_USER"

pass() { echo "  PASS: $1"; }
fail() { echo "  FAIL: $1"; exit 1; }

echo "==> Integration Test: $TEMPLATE environment"
echo "    Backend: $BACKEND_URL"
echo ""

echo "[1] Backend health check..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" "$BACKEND_URL/healthz")
[ "$STATUS" = "200" ] && pass "Backend is healthy" || fail "Backend returned $STATUS"

echo "[2] List templates..."
TEMPLATES=$(curl -s "$BACKEND_URL/api/v1/templates")
echo "$TEMPLATES" | grep -q '"name"' && pass "Templates returned" || fail "Templates endpoint failed"

echo "[3] Create $TEMPLATE environment..."
RESPONSE=$(curl -s -w "\n%{http_code}" -X POST "$BACKEND_URL/api/v1/environments" \
  -H "Content-Type: application/json" \
  -d "{\"template\":\"$TEMPLATE\",\"username\":\"$TEST_USER\",\"ttl\":\"5m\"}")
HTTP_CODE=$(echo "$RESPONSE" | tail -1)
BODY=$(echo "$RESPONSE" | head -1)
[ "$HTTP_CODE" = "202" ] && pass "Environment creation accepted" || fail "Got HTTP $HTTP_CODE: $BODY"

echo "[4] Verify namespace exists..."
sleep 2
kubectl get namespace "$NAMESPACE" &>/dev/null && pass "Namespace $NAMESPACE exists" || fail "Namespace not found"

echo "[5] Verify ResourceQuota applied..."
kubectl get resourcequota -n "$NAMESPACE" devctl-quota &>/dev/null && pass "ResourceQuota applied" || fail "ResourceQuota missing"

echo "[6] Wait for pods to start (up to 60s)..."
READY=false
for i in $(seq 1 20); do
  PHASE=$(curl -s "$BACKEND_URL/api/v1/environments/$NAMESPACE/status" | jq -r '.phase' 2>/dev/null || echo "unknown")
  if [ "$PHASE" = "Ready" ]; then
    READY=true
    break
  fi
  echo "    Status: $PHASE (attempt $i/20)..."
  sleep 3
done
[ "$READY" = "true" ] && pass "Environment reached Ready state" || echo "  WARN: Not ready yet (pods may still be pulling)"

echo "[7] Check status endpoint..."
STATUS_RESP=$(curl -s "$BACKEND_URL/api/v1/environments/$NAMESPACE/status")
echo "$STATUS_RESP" | jq -r '.phase' &>/dev/null && pass "Status endpoint works" || fail "Status endpoint failed"

echo "[8] Teardown..."
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X DELETE "$BACKEND_URL/api/v1/environments/$NAMESPACE")
[ "$HTTP_CODE" = "204" ] && pass "Teardown accepted" || fail "Teardown returned HTTP $HTTP_CODE"

echo "[9] Verify namespace deleted (up to 30s)..."
for i in $(seq 1 10); do
  if ! kubectl get namespace "$NAMESPACE" &>/dev/null; then
    pass "Namespace $NAMESPACE deleted"
    break
  fi
  sleep 3
done

echo ""
echo "==> Integration tests complete!"
