#!/usr/bin/env bash
set -u
cd "$(dirname "$0")"   # всегда работаем из папки, где лежит скрипт

BASE="${BASE:-http://localhost:3030}"
EMAIL="${SMOKE_EMAIL:-admin@example.com}"
PASS="${SMOKE_PASS:-admin12345}"
CSV="${SMOKE_CSV:-csv_import_tests/test.csv}"
fail=0
tmp=$(mktemp)

[ -f "$CSV" ] || { echo "нет файла $CSV (запускаю из $(pwd))"; exit 1; }

# call ожидаемый_код имя аргументы_curl...
call() {
  local want=$1 name=$2 got
  shift 2
  got=$(curl -s -o "$tmp" -w '%{http_code}' "$@")
  if [ "$got" = "$want" ]; then
    echo "ok   $name"
  else
    echo "FAIL $name: ждали $want, получили $got"
    echo "     тело: $(head -c 200 "$tmp")"
    fail=1
  fi
}

login_body() { printf '{"email":"%s","password":"%s"}' "$1" "$2"; }

TOKEN=$(curl -s -X POST "$BASE/api/auth/login" \
  -H 'Content-Type: application/json' \
  -d "$(login_body "$EMAIL" "$PASS")" \
  | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
[ -n "$TOKEN" ] || { echo "FAIL: не получили токен"; exit 1; }

AUTH="Authorization: Bearer $TOKEN"
BODY='{"robot_id":"RB-001","timestamp":"2026-11-23T12:00:00Z","location":{"zone":"A","row":1,"shelf":1},"scan_results":[],"battery_level":87}'

call 200 "health"               "$BASE/health"
call 401 "login wrong password" -X POST "$BASE/api/auth/login" -H 'Content-Type: application/json' -d "$(login_body "$EMAIL" wrong)"
call 401 "dashboard no token"   "$BASE/api/dashboard/current"
call 200 "dashboard"            "$BASE/api/dashboard/current" -H "$AUTH"
call 200 "history"              "$BASE/api/inventory/history?zone=A&limit=5" -H "$AUTH"
call 400 "history bad limit"    "$BASE/api/inventory/history?limit=abc" -H "$AUTH"
call 400 "history bad status"   "$BASE/api/inventory/history?status=abc" -H "$AUTH"
call 401 "robot no token"       -X POST "$BASE/api/robots/data" -d "$BODY"
call 401 "robot wrong token"    -X POST "$BASE/api/robots/data" -H 'Authorization: Bearer robot_token_RB-002' -d "$BODY"
call 200 "robot ok"             -X POST "$BASE/api/robots/data" -H 'Authorization: Bearer robot_token_RB-001' -d "$BODY"
call 400 "import no file"       -X POST "$BASE/api/inventory/import" -H "$AUTH"
call 200 "import ok"            -X POST "$BASE/api/inventory/import" -H "$AUTH" -F "file=@$CSV"

rm -f "$tmp"
exit $fail