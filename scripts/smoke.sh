#!/usr/bin/env bash
set -euo pipefail
BASE="${BASE:-http://localhost:8080/api}"

echo "== health =="
curl -sf "$BASE/health" | head -c 200
echo

echo "== pay create =="
curl -sf -X POST "$BASE/pay/create" -H 'Content-Type: application/json' -d '{
  "merchantId": 1, "merchantOrderNo": "SMK'"$(date +%s)"'", "bookId": 1,
  "payerAccountId": 3, "payeeAccountId": 2,
  "channelCode": "BALANCE", "amount": "1.00"
}' | head -c 400
echo

echo "== profit-sharing parties =="
curl -sf "$BASE/profit-sharing/parties?bookId=1" | head -c 200
echo

echo "smoke ok"
