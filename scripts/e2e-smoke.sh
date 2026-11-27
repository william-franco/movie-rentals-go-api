#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8092}"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

check_json() {
  local url=$1
  local want_substr=$2
  local body
  body=$(curl -sf "$url") || fail "GET $url"
  echo "$body" | grep -q "$want_substr" || fail "GET $url — expected $want_substr, got: $body"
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

EMAIL="smoke-$(date +%s)@example.com"
REGISTER_BODY=$(printf '{"name":"Smoke User","email":"%s","password":"secret123"}' "$EMAIL")
REG=$(curl -sf -X POST "$BASE_URL/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d "$REGISTER_BODY") || fail "register"
TOKEN=$(echo "$REG" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
[[ -n "$TOKEN" ]] || fail "no token"

MOVIE_BODY='{"title":"Smoke Film","director":"CI Director","release_year":2020}'
MOVIE=$(curl -sf -X POST "$BASE_URL/api/v1/movies" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$MOVIE_BODY") || fail "create movie"
MOVIE_ID=$(echo "$MOVIE" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
[[ -n "$MOVIE_ID" ]] || fail "movie id"

DUE_FUTURE=$(date -u -d "+2 days" +%Y-%m-%d 2>/dev/null || date -u -v+2d +%Y-%m-%d)
RENT_BODY=$(printf '{"movie_id":%s,"price_cents":1500,"due_date":"%s"}' "$MOVIE_ID" "$DUE_FUTURE")
RENT=$(curl -sf -X POST "$BASE_URL/api/v1/rentals" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$RENT_BODY") || fail "create rental"
RENT_ID=$(echo "$RENT" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
[[ -n "$RENT_ID" ]] || fail "rental id"

check_json "$BASE_URL/api/v1/rentals" '"price_cents":1500'
check_json "$BASE_URL/api/v1/movies" '"Smoke Film"'

RETURN_BODY=$(printf '{"returned_at":"%s"}' "$DUE_FUTURE")
RETURNED=$(curl -sf -X POST "$BASE_URL/api/v1/rentals/$RENT_ID/return" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$RETURN_BODY") || fail "return"
echo "$RETURNED" | grep -q '"fine_cents":0' || fail "expected no fine on-time return"

DUE_PAST=$(date -u -d "-2 days" +%Y-%m-%d 2>/dev/null || date -u -v-2d +%Y-%m-%d)
RENT2_BODY=$(printf '{"movie_id":%s,"price_cents":800,"due_date":"%s"}' "$MOVIE_ID" "$DUE_PAST")
fail_late="expected create with past due to fail"
code=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$BASE_URL/api/v1/rentals" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$RENT2_BODY") || true
[[ "$code" == "400" ]] || fail "$fail_late (HTTP $code)"

# due tomorrow, return after due with explicit return date (fine path)
DUE_TOMORROW=$(date -u -d "+1 day" +%Y-%m-%d 2>/dev/null || date -u -v+1d +%Y-%m-%d)
RETURN_LATE=$(date -u -d "+3 days" +%Y-%m-%d 2>/dev/null || date -u -v+3d +%Y-%m-%d)
RENT3_BODY=$(printf '{"movie_id":%s,"price_cents":800,"due_date":"%s"}' "$MOVIE_ID" "$DUE_TOMORROW")
RENT3=$(curl -sf -X POST "$BASE_URL/api/v1/rentals" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$RENT3_BODY") || fail "rental for fine"
RENT3_ID=$(echo "$RENT3" | sed -n 's/.*"id":\([0-9]*\).*/\1/p')
FINE_RETURN=$(printf '{"returned_at":"%s"}' "$RETURN_LATE")
LATE=$(curl -sf -X POST "$BASE_URL/api/v1/rentals/$RENT3_ID/return" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$FINE_RETURN") || fail "late return"
echo "$LATE" | grep -q '"fine_cents":' || fail "missing fine_cents"
echo "$LATE" | grep -qv '"fine_cents":0' || fail "expected positive fine"

swagger_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/swagger/index.html" || true)
if [[ "$swagger_code" == "200" ]]; then
  check_status "$BASE_URL/swagger/doc.json"
else
  echo "SKIP swagger (HTTP $swagger_code)"
fi

echo "Smoke E2E done."