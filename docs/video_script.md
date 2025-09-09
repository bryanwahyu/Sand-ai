Project Showcase Video – Sand-ai (1–2 minutes)

Goal
- Show local spin-up, core features (auth, groups, battles, leaderboard), Telegram-like bot webhook, and observability glimpse.

Prep
- Ensure Docker Desktop is running.
- Terminal at repo root.
- Optional: Install OBS (or Screen Studio) and enable mic capture. For terminal-only capture, `asciinema rec demo.cast` works too.

Recording Plan (Timeboxed)
1) Title (5s)
   - Voice: “This is Sand-ai: a scalable social multiplayer backend in Go.”
   - Show the repo root and `architeture.md` Mermaid diagram quickly.

2) Spin Up (15–20s)
   - Run: `docker compose up --build -d`
   - Show: `curl -s localhost:8080/healthz` -> `ok`

3) Seed Demo User (10s)
   - Run: `docker exec -i socialgame-mysql mysql -uroot -psecret game -e "INSERT IGNORE INTO users (email, username, password_hash) VALUES ('alice@example.com','alice','$2a$10$uXg5HkqE2z0bD2WvZqvSlOHTlD4pVk6lYy1x4XH5Pp0W2oXk1E0wK');"`
   - Voice: “Seeding a demo user with password ‘password’.”

4) Auth (10s)
   - Run (from `scripts/demo_commands.sh`): login; copy token env var echo.
   - Voice: “Login returns a JWT-like session token stored in Redis.”

5) Groups & Battles (25–30s)
   - Create two groups, start a battle, fetch battle state.
   - Voice: “Groups persist in MySQL; battle runtime is in-memory now, designed to shard later.”

6) Leaderboard (10s)
   - Run GET `leaderboard/global` (may be empty on first run).
   - Voice: “Leaderboard uses Redis ZSETs with periodic snapshotting.”

7) Bot Webhook (15–20s)
   - POST `/v1/bot/webhook` with `/rank 2025Q3` using the same token.
   - Voice: “Webhook authenticates and returns a formatted reply; production flow would enqueue and respond via Telegram.”

8) Observability (10–15s)
   - Voice: “Add OpenTelemetry + Prometheus for metrics, tracing, and Grafana dashboards.”
   - Show a placeholder dashboard or mention the stack.

9) Close (5s)
   - Voice: “That’s Sand-ai. Scales horizontally with Redis Cluster, MySQL replicas, and sharded battles.”

On-Screen Commands
- Use `scripts/demo_commands.sh` to reproduce the demo reliably.

