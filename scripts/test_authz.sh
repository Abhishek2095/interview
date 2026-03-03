#!/usr/bin/env bash
# test_authz.sh — end-to-end smoke test for the authorization check endpoint.
#
# Usage:
#   ./scripts/test_authz.sh [BASE_URL]
#
# Defaults to http://localhost:8080 when BASE_URL is not provided.
# Requires: curl, jq

set -euo pipefail

BASE="${1:-http://localhost:8080}"
PASS=0
FAIL=0

# ── helpers ────────────────────────────────────────────────────────────────────

green()  { printf '\033[32m%s\033[0m\n' "$*"; }
red()    { printf '\033[31m%s\033[0m\n' "$*"; }
header() { printf '\n\033[1m%s\033[0m\n' "$*"; }

assert_allowed() {
  local label="$1" body="$2"
  local allowed
  allowed=$(echo "$body" | jq -r '.allowed')
  if [[ "$allowed" == "true" ]]; then
    green "  PASS  $label"
    ((PASS++))
  else
    red   "  FAIL  $label — expected allowed=true, got: $body"
    ((FAIL++))
  fi
}

assert_denied() {
  local label="$1" body="$2"
  local allowed
  allowed=$(echo "$body" | jq -r '.allowed')
  if [[ "$allowed" == "false" ]]; then
    green "  PASS  $label"
    ((PASS++))
  else
    red   "  FAIL  $label — expected allowed=false, got: $body"
    ((FAIL++))
  fi
}

assert_status() {
  local label="$1" want="$2" got="$3"
  if [[ "$got" == "$want" ]]; then
    green "  PASS  $label"
    ((PASS++))
  else
    red   "  FAIL  $label — expected HTTP $want, got $got"
    ((FAIL++))
  fi
}

post() {
  curl -s -w '\n%{http_code}' -X POST "$BASE$1" \
    -H 'Content-Type: application/json' \
    -d "$2"
}

check() {
  post /authz/check "$1"
}

# ── seed data ──────────────────────────────────────────────────────────────────

header "=== Seeding test data ==="

# Tenant
TENANT=$(curl -s -X POST "$BASE/tenants" \
  -H 'Content-Type: application/json' \
  -d '{"name":"acme"}')
TENANT_ID=$(echo "$TENANT" | jq -r '.id')
echo "  tenant id = $TENANT_ID"

# Second tenant (used for wrong-tenant tests)
TENANT2=$(curl -s -X POST "$BASE/tenants" \
  -H 'Content-Type: application/json' \
  -d '{"name":"globex"}')
TENANT2_ID=$(echo "$TENANT2" | jq -r '.id')
echo "  tenant2 id = $TENANT2_ID"

# User in tenant acme
USER=$(curl -s -X POST "$BASE/users" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"alice\",\"tenant_id\":$TENANT_ID}")
USER_ID=$(echo "$USER" | jq -r '.id')
echo "  user id = $USER_ID"

# Permission: read on doc/* in acme
PERM_READ=$(curl -s -X POST "$BASE/permissions" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"doc-wildcard-read\",\"tenant_id\":$TENANT_ID,\"resource_type\":\"doc\",\"resource_id\":\"*\",\"access_level\":\"read\"}")
PERM_READ_ID=$(echo "$PERM_READ" | jq -r '.id')
echo "  permission (doc/* read) id = $PERM_READ_ID"

# Permission: write on invoice/42 in acme
PERM_WRITE=$(curl -s -X POST "$BASE/permissions" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"invoice-42-write\",\"tenant_id\":$TENANT_ID,\"resource_type\":\"invoice\",\"resource_id\":\"42\",\"access_level\":\"write\"}")
PERM_WRITE_ID=$(echo "$PERM_WRITE" | jq -r '.id')
echo "  permission (invoice/42 write) id = $PERM_WRITE_ID"

# Role: viewer (has doc/* read)
ROLE_VIEWER=$(curl -s -X POST "$BASE/roles" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"viewer\",\"tenant_id\":$TENANT_ID}")
ROLE_VIEWER_ID=$(echo "$ROLE_VIEWER" | jq -r '.id')
echo "  role viewer id = $ROLE_VIEWER_ID"

curl -s -X POST "$BASE/roles/$ROLE_VIEWER_ID/access" \
  -H 'Content-Type: application/json' \
  -d "{\"access_id\":$PERM_READ_ID,\"access_type\":\"permission\"}" > /dev/null

# Role: editor (inherits viewer + has invoice/42 write)
ROLE_EDITOR=$(curl -s -X POST "$BASE/roles" \
  -H 'Content-Type: application/json' \
  -d "{\"name\":\"editor\",\"tenant_id\":$TENANT_ID}")
ROLE_EDITOR_ID=$(echo "$ROLE_EDITOR" | jq -r '.id')
echo "  role editor id = $ROLE_EDITOR_ID"

curl -s -X POST "$BASE/roles/$ROLE_EDITOR_ID/access" \
  -H 'Content-Type: application/json' \
  -d "{\"access_id\":$ROLE_VIEWER_ID,\"access_type\":\"role\"}" > /dev/null  # inherits viewer

curl -s -X POST "$BASE/roles/$ROLE_EDITOR_ID/access" \
  -H 'Content-Type: application/json' \
  -d "{\"access_id\":$PERM_WRITE_ID,\"access_type\":\"permission\"}" > /dev/null

# Assign editor role to alice
curl -s -X POST "$BASE/role-assignments" \
  -H 'Content-Type: application/json' \
  -d "{\"user_id\":$USER_ID,\"role_id\":$ROLE_EDITOR_ID}" > /dev/null
echo "  alice assigned editor role"

# ── positive cases ─────────────────────────────────────────────────────────────

header "=== Positive checks (expect allowed=true) ==="

# 1. Exact wildcard: alice can read any doc
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"doc\",\"resource_id\":\"doc-123\",\"access_level\":\"read\"}")
BODY=$(echo "$RESP" | head -1)
assert_allowed "alice read doc/doc-123 (wildcard perm)" "$BODY"

# 2. Alice can write invoice/42 (direct permission)
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"invoice\",\"resource_id\":\"42\",\"access_level\":\"write\"}")
BODY=$(echo "$RESP" | head -1)
assert_allowed "alice write invoice/42 (direct permission)" "$BODY"

# 3. Access level hierarchy: write perm satisfies a read request
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"invoice\",\"resource_id\":\"42\",\"access_level\":\"read\"}")
BODY=$(echo "$RESP" | head -1)
assert_allowed "alice read invoice/42 (write perm covers read)" "$BODY"

# 4. Inherited permission: editor inherits viewer's doc/* read via role chain
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"doc\",\"resource_id\":\"any-doc\",\"access_level\":\"read\"}")
BODY=$(echo "$RESP" | head -1)
assert_allowed "alice read doc/any-doc (inherited via role chain)" "$BODY"

# ── negative cases ─────────────────────────────────────────────────────────────

header "=== Negative checks (expect allowed=false) ==="

# 5. Alice has no admin permission
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"doc\",\"resource_id\":\"doc-123\",\"access_level\":\"admin\"}")
BODY=$(echo "$RESP" | head -1)
assert_denied "alice admin doc/doc-123 (no admin perm)" "$BODY"

# 6. Wrong resource type
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"report\",\"resource_id\":\"42\",\"access_level\":\"read\"}")
BODY=$(echo "$RESP" | head -1)
assert_denied "alice read report/42 (no perm for 'report' type)" "$BODY"

# 7. Exact resource ID that doesn't match and has no wildcard
RESP=$(check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"invoice\",\"resource_id\":\"99\",\"access_level\":\"write\"}")
BODY=$(echo "$RESP" | head -1)
assert_denied "alice write invoice/99 (perm only covers invoice/42)" "$BODY"

# 8. User belongs to different tenant
RESP=$(check "{\"tenant_id\":$TENANT2_ID,\"user_id\":$USER_ID,\"resource_type\":\"doc\",\"resource_id\":\"doc-123\",\"access_level\":\"read\"}")
BODY=$(echo "$RESP" | head -1)
assert_denied "alice check under wrong tenant (tenant mismatch)" "$BODY"

# ── validation error cases ─────────────────────────────────────────────────────

header "=== Validation error checks (expect HTTP 400) ==="

# 9. Missing access_level
RESULT=$(post /authz/check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"doc\",\"resource_id\":\"1\"}")
STATUS=$(echo "$RESULT" | tail -1)
assert_status "missing access_level → 400" "400" "$STATUS"

# 10. Invalid access_level
RESULT=$(post /authz/check "{\"tenant_id\":$TENANT_ID,\"user_id\":$USER_ID,\"resource_type\":\"doc\",\"resource_id\":\"1\",\"access_level\":\"superadmin\"}")
STATUS=$(echo "$RESULT" | tail -1)
assert_status "invalid access_level 'superadmin' → 400" "400" "$STATUS"

# 11. Missing user_id
RESULT=$(post /authz/check "{\"tenant_id\":$TENANT_ID,\"resource_type\":\"doc\",\"resource_id\":\"1\",\"access_level\":\"read\"}")
STATUS=$(echo "$RESULT" | tail -1)
assert_status "missing user_id → 400" "400" "$STATUS"

# ── summary ────────────────────────────────────────────────────────────────────

header "=== Results ==="
echo "  Passed: $PASS"
echo "  Failed: $FAIL"

if [[ $FAIL -gt 0 ]]; then
  red "Some checks failed."
  exit 1
else
  green "All checks passed."
fi
