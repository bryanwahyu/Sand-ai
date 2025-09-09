Sand-ai Architecture and Scale Plan

High-Level Architecture (Arsitektur Tingkat Tinggi)
- API Service (Go, stateless): Exposes REST endpoints (`/v1/...`) via Gorilla Mux. Scales horizontally behind a load balancer (Nginx/ALB/Ingress).
- Redis Cluster: Sessions (`session:{token}`), rate-limits, short-lived social features, and Leaderboard ZSETs (`lb:{season}`). Use Cluster or Redis Sentinel for HA.
- MySQL (Primary + Read Replicas): System of record for users, groups, battles metadata. Use connection pooling and read/write split.
- Battle Service: Currently in-memory manager. For scale, isolate as a separate service with sharding + sticky routing by `battleID`.
- Queue/Stream: Kafka/Redpanda or Redis Streams for async jobs (bot replies, snapshots, notifications).
- Observability Stack: OpenTelemetry SDK in app; Prometheus metrics; Grafana dashboards; Logs to Loki/ELK; Tracing to Tempo/Jaeger.
- Edge/Webhook: Public endpoint for Telegram (`/v1/bot/webhook`) with request auth + rate limits. Optionally front by Cloudflare/APIGW.

Diagrams (Mermaid)
- All diagrams below use Mermaid. In GitHub and VS Code you can render these by using the built-in renderer or installing a Mermaid preview extension.
- Edit diagrams by modifying the fenced code blocks marked with `mermaid`.

Mermaid – High-Level Architecture
```mermaid
graph TD
  subgraph Edge
    TG[Telegram] -->|webhook| LB[Ingress / Load Balancer]
    U[Clients] --> LB
  end
  subgraph Compute
    AP1[(API Pod 1)]
    AP2[(API Pod N)]
    B1[[Battle Shard A]]
    B2[[Battle Shard B]]
    W1[[Bot Worker(s)]]
    Q[(Queue / Stream)]
  end
  subgraph Data
    R[(Redis Cluster)]
    MP[(MySQL Primary)]
    MR[(MySQL Replicas)]
  end
  subgraph Observability
    P[Prometheus]
    G[Grafana / Tempo / Loki]
  end

  LB --> AP1
  LB --> AP2
  AP1 <--> R
  AP2 <--> R
  AP1 --> MP
  AP2 --> MP
  MP --> MR
  AP1 --> Q
  AP2 --> Q
  Q --> W1
  AP1 <--> B1
  AP2 <--> B2
  B1 <--> R
  B2 <--> R
  W1 -->|sendMessage| TG

  %% Telemetry
  AP1 --> P
  AP2 --> P
  B1 --> P
  B2 --> P
  R --> P
  MP --> P
  P --> G
```

Request Flow (Alur Permintaan)
- Auth: API -> Redis session lookup -> proceed. Login is rate-limited via Redis.
- Groups/Battles: API writes metadata to MySQL; battle runtime processed in Battle Service; periodic state snapshots to Redis/MySQL.
- Leaderboard: Writes to Redis ZSET; periodic snapshot/rollup to MySQL for history.
- Bot Webhook: Telegram -> Edge -> API webhook -> enqueue command -> worker processes -> replies via Telegram Bot API.

Scaling To 1 Million Users (Skala ke 1 Juta Pengguna)
- Assumptions: 1M MAU, ~50–150k DAU, peak 300–1,500 RPS depending on feature mix. Plan for N+2 headroom.
- API Layer:
  - Stateless containers; autoscale via HPA on CPU/RPS/P95 latency. Start with 6–12 pods (500m–1 CPU each) and scale out.
  - Keep handlers I/O-bound; avoid long-running work in request path; offload to queue.
- Redis:
  - Move to Redis Cluster (3 masters, 3 replicas). Use hash tags for hot keys where needed. Lua-based rate limits to reduce round trips.
  - Memory sizing: sessions + rate limiting + ZSETs; set TTLs; use eviction policy for non-critical caches.
- MySQL:
  - Primary + 2–3 replicas; read-mostly traffic to replicas. Enable connection pools (`max_open_conns`, `max_idle_conns`, `conn_max_lifetime`).
  - Add covering indexes for login, group, leaderboard reads. Consider partitioning large tables (by season or time) and eventually sharding by user ID if needed.
- Battle Runtime:
  - Replace single-process in-memory manager with a dedicated Battle Service. Shard by `battleID` using consistent hashing; sticky route all actions for a battle to the same shard.
  - Store periodic snapshots/checkpoints (e.g., every N ticks) in Redis for fast recovery and warm restarts.
- Webhook/Bot:
  - Make webhook handler O(1): authenticate + enqueue; processing done by workers. Workers can scale independently.
- Caching/Hot Paths:
  - Cache group lookups, user profiles, and leaderboard pages in Redis with short TTLs (1–5 min). Use cache stampede protection.
- Delivery & Infra:
  - Run under Kubernetes; use PodDisruptionBudgets, HPA/VPA, and readiness probes. Terminate TLS at the edge. Use blue/green or canary deploys.

Bottlenecks (Titik Sempit) & Fixes
- In-memory Battle Manager: Single node state limits throughput and HA. Fix: externalize into sharded Battle Service + checkpointing as above.
- Single Redis Instance: Risks saturation and failover gaps. Fix: Redis Cluster or managed Redis (AWS ElastiCache/Memorystore) with multi-AZ.
- Single MySQL Primary: Write throughput and lock contention. Fix: schema/index tuning, batching, idempotency; consider logical sharding by user/season if writes surge.
- Synchronous Webhook Work: Doing heavy work in the webhook blocks Telegram retries. Fix: authenticate and enqueue; return 200 quickly; workers handle business logic.
- Rate-Limit Chattiness: Multiple Redis ops per request. Fix: Lua scripts or token-bucket library with pipelining; co-locate Redis with app AZs.
- Build/Deploy Drift: Dockerfile references `./cmd/server` but repo has `./cmd/api`. Fix Docker build target to avoid CI/CD breakage.

Telegram Integration (Integrasi Telegram)
- Security:
  - Use Telegram secret token header (`X-Telegram-Bot-Api-Secret-Token`) and validate per webhook call.
  - Verify `update_id` idempotency (store last processed per chat/user in Redis with TTL) to avoid duplicates.
  - Optional IP allowlist per Telegram docs or sit behind WAF.
- Webhook Flow:
  1) Telegram -> `/v1/bot/webhook` (auth middleware optional if you also allow guest bot commands).
  2) Validate secret; parse message/command.
  3) Enqueue command to `bot-commands` stream/queue with metadata (chat_id, user_id, text, ts, dedupe key).
  4) Worker consumes, calls internal services (group join, leaderboard, battle start), and sends response via `sendMessage` API.
  5) Outbox: persist outgoing messages in an outbox (DB table or Redis Stream) and a sender worker handles retries/backoff.
- Rate Limits & Backoff:
  - Respect Telegram per-bot limits. Implement exponential backoff on `429` with `retry_after`.
- Telemetry:
  - Track command latency, success/error, and retry counts. Add logs with chat_id/user_id (PII-safe).
- Setup Steps:
  - Create bot with @BotFather; get token.
  - Set webhook URL (`https://api.example.com/v1/bot/webhook`) with secret token.
  - Store bot token/secret in Vault/Secrets Manager; mount to workers.

Mermaid – Telegram Webhook Sequence
```mermaid
sequenceDiagram
  participant TG as Telegram
  participant LB as Ingress
  participant API as API Webhook
  participant Q as Queue/Stream
  participant BW as Bot Worker
  participant SVC as Internal Services
  participant TA as Telegram API

  TG->>LB: POST /v1/bot/webhook
  LB->>API: Forward with secret header
  API->>API: Validate secret + dedupe
  API->>Q: Enqueue command
  API-->>TG: 200 OK
  BW->>Q: Consume command
  BW->>SVC: Join group / rank / battle start
  SVC-->>BW: Result
  BW->>TA: sendMessage
  TA-->>BW: 200 OK / 429 retry_after
```

Monitoring & Analytics (Pemantauan & Analitik)
- Metrics (Prometheus):
  - HTTP: `requests_total`, `request_duration_seconds` (P50/P90/P99), error rates.
  - Redis: ops/sec, latency, memory, evictions, keyspace hits/misses.
  - MySQL: QPS, slow queries, lock waits, replication lag.
  - Battle: active battles, tick duration, queue depth, snapshot latency.
  - Bot: webhook RPS, enqueue latency, worker processing time, sendMessage success/429s.
- Tracing (OpenTelemetry): instrument handlers, DB calls, Redis ops, and bot workers; propagate trace IDs in logs.
- Logging: structured JSON via zap; include request ID, user ID (hashed), route, status, latency. Ship to Loki/ELK.
- Alerting: SLO-based alerts (e.g., 99% < 300ms), error budget burn rates, DB replication lag, Redis failover, queue backlogs.
- Business Analytics: events for login, group join, battle start/finish, gift/help. Stream to warehouse (BigQuery/ClickHouse) via ETL/Segment.

Video Script (1–2 Minutes) – Showcase
- Scene 1 (5s): Title card “Sand-ai: Scalable Social Multiplayer Backend (Go)”.
- Scene 2 (15s): `docker compose up --build` starting MySQL/Redis/app; show health at `/healthz` and Swagger.
- Scene 3 (20s): Curl login, create group, start battle; show JSON responses. Split screen with logs.
- Scene 4 (15s): Leaderboard fetch `/v1/leaderboard/global`. Briefly show Redis ZSET keys with `ZRANGE` (optional).
- Scene 5 (20s): Bot demo: POST to `/v1/bot/webhook` with `/rank 2025Q3`; show structured reply JSON and log line.
- Scene 6 (15s): Grafana dashboard: HTTP P95, Redis ops, DB QPS, bot worker latency. Close with architecture diagram.
- Tools: OBS or Screen Studio; KeyCastr for keystrokes; small zoomed terminal; dark theme; subtitles.
- Commands you can record quickly:
  - `docker compose up --build`
  - `curl -s -X POST http://localhost:8080/v1/auth/login ...`
  - `curl -s -X POST http://localhost:8080/v1/groups ...`
  - `curl -s -X POST http://localhost:8080/v1/battles ...`
  - `curl -s 'http://localhost:8080/v1/leaderboard/global?season=2025Q3&limit=5'`
  - `curl -s -X POST http://localhost:8080/v1/bot/webhook -d '{"text":"/rank 2025Q3"}'`

Next Steps (Langkah Lanjutan)
- Decide on Redis Cluster/managed service and size memory based on session + leaderboard footprint.
- Extract Battle Manager to its own service (or at least add snapshotting + sticky routing) before heavy load.
- Add OpenTelemetry instrumentation and Prometheus exporters; ship dashboards.
- Harden `/v1/bot/webhook`: secret validation + enqueue to a stream; add a bot worker.
- Fix Docker build target (`./cmd/api`) to stabilize deployments.
