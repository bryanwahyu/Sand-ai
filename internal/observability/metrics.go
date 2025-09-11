package observability

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    BattleStarts = promauto.NewCounter(prometheus.CounterOpts{
        Name: "battle_starts_total",
        Help: "Number of battles started",
    })
    BattleActions = promauto.NewCounter(prometheus.CounterOpts{
        Name: "battle_actions_total",
        Help: "Number of battle actions submitted",
    })
    WebhookEnqueued = promauto.NewCounter(prometheus.CounterOpts{
        Name: "webhook_enqueued_total",
        Help: "Number of webhook commands enqueued",
    })
    WorkerProcessed = promauto.NewCounter(prometheus.CounterOpts{
        Name: "worker_processed_total",
        Help: "Number of worker commands processed",
    })
)

