#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8092}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.com}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-admin123456}"

fail() { echo "FAIL: $*" >&2; exit 1; }

echo "Smoke at $BASE_URL"
curl -sf "$BASE_URL/health" | grep -q ok || fail health

ADM=$(curl -sf -X POST "$BASE_URL/api/v1/auth/admin/login" -H "Content-Type: application/json" \
  -d "$(printf '{"email":"%s","password":"%s"}' "$ADMIN_EMAIL" "$ADMIN_PASSWORD")") || fail admin
ATOKEN=$(echo "$ADM" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

curl -sf -X POST "$BASE_URL/api/v1/movies" -H "Authorization: Bearer $ATOKEN" -H "Content-Type: application/json" \
  -d '{"title":"Smoke","director":"Dir"}' | grep -q Smoke || fail movie

EMAIL="c-$(date +%s)@example.com"
CLI=$(curl -sf -X POST "$BASE_URL/api/v1/auth/client/register" -H "Content-Type: application/json" \
  -d "$(printf '{"name":"C","email":"%s","password":"secret123","phone":"11","cep":"01310100","number":"1"}' "$EMAIL")") || fail register
CTOKEN=$(echo "$CLI" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
DUE=$(date -u -d "+2 days" +%Y-%m-%d 2>/dev/null || date -u -v+2d +%Y-%m-%d)

curl -sf -X POST "$BASE_URL/api/v1/rentals" -H "Authorization: Bearer $CTOKEN" -H "Content-Type: application/json" \
  -d "$(printf '{"movie_id":1,"price_cents":900,"due_date":"%s"}' "$DUE")" | grep -q open || fail rental

curl -sf -H "Authorization: Bearer $CTOKEN" "$BASE_URL/api/v1/clients/me/rentals" | grep -q movie_id || fail history

echo "Smoke done."