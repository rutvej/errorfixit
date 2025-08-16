#!/usr/bin/env bash
# simple secret scan: look for common token names and high-entropy strings
set -euo pipefail
echo "Running lightweight secret scan..."
# patterns to check
patterns=("API_KEY" "APIKEY" "TOKEN" "PASSWORD" "PRIVATE_KEY" "SECRET" "AWS_SECRET" "GITHUB_TOKEN")
for p in "${patterns[@]}"; do
  echo "Searching for $p..."
  grep -RIn --exclude-dir=.git --exclude=dist --exclude=node_modules --exclude=vendor --binary-files=without-match "$p" || true
done
# entropy check (base64-like long strings)
echo "Searching for high-entropy strings..."
grep -RIn --exclude-dir=.git --exclude=dist --exclude=node_modules --exclude=vendor -E "[A-Za-z0-9_\-]{40,}" || true

echo "Secret scan complete (lightweight). For stricter scanning use truffleHog or git-secrets."
