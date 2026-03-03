#!/usr/bin/env bash
set -euo pipefail

BASE="http://localhost:8080"

echo "=== 1. Create 3 users ==="

USER1=$(curl -s -X POST "$BASE/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com"}')
echo "User 1: $USER1"
USER1_ID=$(echo "$USER1" | jq -r '.id')

USER2=$(curl -s -X POST "$BASE/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob","email":"bob@example.com"}')
echo "User 2: $USER2"
USER2_ID=$(echo "$USER2" | jq -r '.id')

USER3=$(curl -s -X POST "$BASE/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"Charlie","email":"charlie@example.com"}')
echo "User 3: $USER3"
USER3_ID=$(echo "$USER3" | jq -r '.id')

echo ""
echo "=== 2. Create group with all 3 users ==="

GROUP=$(curl -s -X POST "$BASE/groups" \
  -H "Content-Type: application/json" \
  -d "{\"name\":\"Trip Fund\",\"members\":[\"$USER1_ID\",\"$USER2_ID\",\"$USER3_ID\"]}")
echo "Group: $GROUP"
GROUP_ID=$(echo "$GROUP" | jq -r '.id')

echo ""
echo "=== 3. Transaction 1: Equal split (Alice pays 3000 paisa / 30.00) ==="

TXN1=$(curl -s -X POST "$BASE/transactions" \
  -H "Content-Type: application/json" \
  -d "{
    \"group_id\": \"$GROUP_ID\",
    \"user_id\": \"$USER1_ID\",
    \"amount\": 3000,
    \"split_way\": \"equal\"
  }")
echo "Transaction 1 (equal): $(echo "$TXN1" | jq .)"

echo ""
echo "=== 4. Transaction 2: Percentage split (Bob pays 10000 paisa / 100.00) ==="

TXN2=$(curl -s -X POST "$BASE/transactions" \
  -H "Content-Type: application/json" \
  -d "{
    \"group_id\": \"$GROUP_ID\",
    \"user_id\": \"$USER2_ID\",
    \"amount\": 10000,
    \"split_way\": \"percentage\",
    \"splits\": [
      {\"user_id\": \"$USER1_ID\", \"percent\": 50},
      {\"user_id\": \"$USER2_ID\", \"percent\": 30},
      {\"user_id\": \"$USER3_ID\", \"percent\": 20}
    ]
  }")
echo "Transaction 2 (percentage): $(echo "$TXN2" | jq .)"

echo ""
echo "=== 5. Verify: list all transactions ==="
curl -s "$BASE/transactions" | jq .
