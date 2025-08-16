#!/usr/bin/env bash
# Minimal smoke test: post a log and wait until status becomes analyzed (timeout 120s)
set -euo pipefail
BASE=${BASE:-http://localhost:8090}
echo "Posting test log..."
RESP=$(curl -s -X POST "$BASE/log" -H 'Content-Type: application/json' -d '{"message":"smoke test error","stacktrace":"stacktrace"}')
ID=$(echo "$RESP" | python3 - <<'PY'
import sys, json
try:
  obj = json.load(sys.stdin)
  idv = obj.get('id')
  if idv is None:
    sys.exit(2)
  print(int(idv))
except Exception:
  sys.exit(2)
PY
)
if [ $? -ne 0 ] || [ -z "$ID" ]; then
  echo "Failed to create log. Response: $RESP"
  exit 2
fi
echo "Created log id=$ID"
S=0
while [ $S -lt 600 ]; do
  if command -v jq >/dev/null 2>&1; then
    STATUS=$(curl -s "$BASE/logs" | jq -r --argjson id "$ID" '.[] | select(.id == $id) | .status' 2>/dev/null || echo "")
  else
    STATUS=$(curl -s "$BASE/logs" | python3 - <<PY
import sys, json
try:
    arr = json.load(sys.stdin)
    id = ${ID}
    for x in arr:
        if x.get('id') == id:
            print(x.get('status',''))
            break
    else:
        print('')
except Exception:
    print('')
PY
)
  fi
  if [ "$STATUS" = "analyzed" ]; then
    echo "Log $ID analyzed"
    curl -s "$BASE/logs" | python3 -c "import sys,json
arr=json.load(sys.stdin)
ID=${ID}
print(next((x.get('resolution','') for x in arr if x.get('id')==ID),'') )"
    exit 0
  fi
  sleep 1
  S=$((S+1))
done
echo "Timeout waiting for analysis"
exit 2
