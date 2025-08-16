#!/bin/bash
# Simple helper to create a log via curl
set -e
API=${1:-http://localhost:8090}
MESSAGE=${2:-"Example error from curl"}
STACK=${3:-"main.go:123\nother.go:45"}

curl -sS -X POST "$API/log" \
  -H "Content-Type: application/json" \
  -d "{\"message\":\"$MESSAGE\",\"stacktrace\":\"$STACK\"}" | jq || true

echo "\nPosted log to $API/log"
