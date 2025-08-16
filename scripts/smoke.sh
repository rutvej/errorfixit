#!/usr/bin/env bash
# Minimal smoke test: post a log and wait until status becomes analyzed (timeout 120s)
set -euo pipefail
BASE=${BASE:-http://localhost:8090}
echo "Posting test log..."
ID=$(curl -s -X POST "$BASE/log" -H 'Content-Type: application/json' -d '{"message":"smoke test error","stacktrace":"stacktrace"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["id"])')
echo "Created log id=$ID"
S=0
while [ $S -lt 600 ]; do
  STATUS=$(curl -s "$BASE/logs" | python3 -c "import sys,json
arr=json.load(sys.stdin)
ID=${ID}
print(next((x.get('status','') for x in arr if x.get('id')==ID),'') )")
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
