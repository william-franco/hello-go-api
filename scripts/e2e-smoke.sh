#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8090}"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

check_json() {
  local url=$1
  local want_substr=$2
  local body
  body=$(curl -sf "$url") || fail "GET $url"
  echo "$body" | grep -q "$want_substr" || fail "GET $url — esperava conter $want_substr, obteve: $body"
  echo "OK  $url"
}

check_status() {
  local url=$1
  local code
  code=$(curl -sf -o /dev/null -w "%{http_code}" "$url") || fail "GET $url"
  [[ "$code" == "200" ]] || fail "GET $url — HTTP $code"
  echo "OK  $url (HTTP 200)"
}

echo "Smoke E2E at $BASE_URL"
check_json "$BASE_URL/health" '"status":"ok"'
check_json "$BASE_URL/api/v1/hello" '"message":"Hello, World!"'
check_json "$BASE_URL/api/v1/hello/Ana" '"message":"Hello, Ana!"'

swagger_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/swagger/index.html" || true)
if [[ "$swagger_code" == "200" ]]; then
  check_status "$BASE_URL/swagger/doc.json"
  check_status "$BASE_URL/swagger/index.html"
else
  echo "SKIP swagger (non-dev, HTTP $swagger_code)"
fi

echo "Smoke E2E done."