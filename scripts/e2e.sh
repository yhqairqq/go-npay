#!/usr/bin/env bash
# 端到端：余额支付 → 分账查询；MOCK 异步支付 → 渠道通知 → 分账
set -euo pipefail
BASE="${BASE:-http://localhost:8080/api}"
TS="$(date +%s)"

json_field() {
  python3 -c "import sys,json; d=json.load(sys.stdin); print($1)" 2>/dev/null || echo ""
}

echo "== 1. 余额支付 =="
PAY_RESP=$(curl -sf -X POST "$BASE/pay/create" -H 'Content-Type: application/json' -d '{
  "merchantId": 1, "merchantOrderNo": "E2E_BAL_'"$TS"'", "bookId": 1,
  "payerAccountId": 3, "payeeAccountId": 2,
  "channelCode": "BALANCE", "amount": "10.00", "sceneCode": "BALANCE_PAY"
}')
echo "$PAY_RESP" | head -c 300
echo
PAY_NO=$(echo "$PAY_RESP" | json_field "d.get('data',{}).get('payOrderNo','')")
echo "payOrderNo=${PAY_NO:-<empty>}"
if [[ -n "$PAY_NO" ]]; then
  echo "== 2. 分账单（按 payOrderNo） =="
  curl -s "$BASE/profit-sharing/split-orders?bookId=1&bizNo=$PAY_NO" | head -c 400 || true
  echo
fi

echo "== 3. MOCK 异步支付 =="
MOCK_RESP=$(curl -sf -X POST "$BASE/pay/create" -H 'Content-Type: application/json' -d '{
  "merchantId": 1, "merchantOrderNo": "E2E_MOCK_'"$TS"'", "bookId": 1,
  "payerAccountId": 3, "payeeAccountId": 2,
  "channelCode": "MOCK", "amount": "5.00", "sceneCode": "BALANCE_PAY"
}')
echo "$MOCK_RESP" | head -c 300
echo
MOCK_NO=$(echo "$MOCK_RESP" | json_field "d.get('data',{}).get('payOrderNo','')")
if [[ -n "$MOCK_NO" ]]; then
  echo "== 4. MOCK 渠道通知 =="
  curl -sf -X POST "$BASE/channel/notify/MOCK" -H 'Content-Type: application/json' -d '{
    "payOrderNo": "'"$MOCK_NO"'",
    "notifyId": "E2E_NOTIFY_'"$TS"'",
    "channelTradeNo": "MOCK_'"$TS"'",
    "status": "SUCCESS"
  }'
  echo
  echo "== 5. MOCK 分账单 =="
  curl -s "$BASE/profit-sharing/split-orders?bookId=1&bizNo=$MOCK_NO" | head -c 400 || true
  echo
fi

echo "== 6. User demo =="
curl -sf -X POST "$BASE/demo/users" -H 'Content-Type: application/json' \
  -d '{"name":"e2e-user","email":"e2e'"$TS"'@test.local"}' | head -c 200
echo
curl -sf "$BASE/demo/users" | head -c 200
echo

echo "e2e ok"
