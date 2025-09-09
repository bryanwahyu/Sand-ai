#!/usr/bin/env bash
set -euo pipefail

# Simple end-to-end demo script for Sand-ai
# Requirements: Docker Desktop, curl, jq (optional)

BASE_URL=${BASE_URL:-http://localhost:8080}

cyan() { printf "\033[36m%s\033[0m\n" "$*"; }

wait_for_health() {
  cyan "[1/8] Waiting for API health at $BASE_URL/healthz ..."
  for i in {1..60}; do
    if curl -fsS "$BASE_URL/healthz" >/dev/null; then
      echo "OK"
      return 0
    fi
    sleep 1
  done
  echo "API not healthy in time" >&2
  exit 1
}

seed_user() {
  cyan "[2/8] Seeding demo user (alice@example.com / password) ..."
  docker exec -i socialgame-mysql \
    mysql -uroot -psecret game \
    -e "INSERT IGNORE INTO users (email, username, password_hash) VALUES ('alice@example.com','alice','$2a$10$uXg5HkqE2z0bD2WvZqvSlOHTlD4pVk6lYy1x4XH5Pp0W2oXk1E0wK');" || true
}

login() {
  cyan "[3/8] Logging in ..."
  RESP=$(curl -sS -X POST "$BASE_URL/v1/auth/login" -H 'Content-Type: application/json' \
    -d '{"email":"alice@example.com","password":"password"}')
  echo "$RESP" | jq . 2>/dev/null || echo "$RESP"
  TOKEN=$(echo "$RESP" | jq -r .token 2>/dev/null || true)
  if [[ -z "${TOKEN:-}" || "$TOKEN" == "null" ]]; then
    echo "Failed to obtain token" >&2
    exit 1
  fi
  export TOKEN
  cyan "Token acquired"
}

create_groups() {
  cyan "[4/8] Creating groups Alpha and Beta ..."
  G1=$(curl -sS -X POST "$BASE_URL/v1/groups" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"Alpha"}')
  G2=$(curl -sS -X POST "$BASE_URL/v1/groups" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"name":"Beta"}')
  echo "$G1" | jq . 2>/dev/null || echo "$G1"
  echo "$G2" | jq . 2>/dev/null || echo "$G2"
  GID1=$(echo "$G1" | jq -r .id 2>/dev/null || echo 1)
  GID2=$(echo "$G2" | jq -r .id 2>/dev/null || echo 2)
  export GID1 GID2
}

start_battle() {
  cyan "[5/8] Starting a battle between $GID1 and $GID2 ..."
  RESP=$(curl -sS -X POST "$BASE_URL/v1/battles" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d "{\"groupAId\":$GID1, \"groupBId\":$GID2}")
  echo "$RESP" | jq . 2>/dev/null || echo "$RESP"
  BID=$(echo "$RESP" | jq -r .id 2>/dev/null || true)
  export BID
}

get_battle() {
  cyan "[6/8] Fetching battle state ..."
  [[ -n "${BID:-}" ]] || return 0
  RESP=$(curl -sS "$BASE_URL/v1/battles/$BID" -H "Authorization: Bearer $TOKEN")
  echo "$RESP" | jq . 2>/dev/null || echo "$RESP"
}

leaderboard() {
  cyan "[7/8] Fetching leaderboard (may be empty) ..."
  RESP=$(curl -sS "$BASE_URL/v1/leaderboard/global?season=2025Q3&limit=5")
  echo "$RESP" | jq . 2>/dev/null || echo "$RESP"
}

bot_webhook() {
  cyan "[8/8] Bot webhook: /rank 2025Q3 ..."
  RESP=$(curl -sS -X POST "$BASE_URL/v1/bot/webhook" -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' -d '{"text":"/rank 2025Q3"}')
  echo "$RESP" | jq . 2>/dev/null || echo "$RESP"
}

main() {
  cyan "Starting demo..."
  docker compose up -d --build
  wait_for_health
  seed_user
  login
  create_groups
  start_battle
  get_battle
  leaderboard
  bot_webhook
  cyan "Demo complete."
}

main "$@"

