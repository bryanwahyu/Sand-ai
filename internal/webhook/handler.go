package webhook

import (
    "encoding/json"
    "net/http"
    "strings"

    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    "socialgame/pkg/config"
    "context"
    "socialgame/internal/observability"
)

type Handler struct {
    cfg *config.Config
    rdb *redis.Client
    log *zap.Logger
}

func NewHandler(cfg *config.Config, rdb *redis.Client, log *zap.Logger) *Handler {
    return &Handler{cfg: cfg, rdb: rdb, log: log}
}

type TelegramUpdate struct {
    UpdateID int64 `json:"update_id"`
    Message struct {
        Chat struct{ ID int64 `json:"id"` } `json:"chat"`
        From struct{ ID int64 `json:"id"` } `json:"from"`
        Text string `json:"text"`
        Date int64  `json:"date"`
    } `json:"message"`
}

func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
    // Validate Telegram secret header if configured
    if sec := strings.TrimSpace(h.cfg.BotSecret); sec != "" {
        if r.Header.Get("X-Telegram-Bot-Api-Secret-Token") != sec {
            http.Error(w, "forbidden", http.StatusForbidden)
            return
        }
    }
    var upd TelegramUpdate
    if err := json.NewDecoder(r.Body).Decode(&upd); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    // Minimal dedupe key: update_id
    fields := map[string]any{
        "update_id": upd.UpdateID,
        "chat_id":   upd.Message.Chat.ID,
        "user_id":   upd.Message.From.ID,
        "text":      upd.Message.Text,
        "date":      upd.Message.Date,
    }
    ctx := r.Context()
    // XADD to Redis Stream
    if _, err := h.rdb.XAdd(ctx, &redis.XAddArgs{Stream: h.cfg.BotStream, Values: fields}).Result(); err != nil {
        h.log.Sugar().Errorw("enqueue bot command failed", "error", err)
        http.Error(w, "enqueue failed", http.StatusInternalServerError)
        return
    }
    observability.WebhookEnqueued.Inc()
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write([]byte("ok"))
}

// Simple enqueue API for local tests
type SimpleBotReq struct { Text string `json:"text"` }

func (h *Handler) LocalWebhook(w http.ResponseWriter, r *http.Request) {
    var req SimpleBotReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil { http.Error(w, "bad request", 400); return }
    ctx := context.Background()
    fields := map[string]any{"text": req.Text, "update_id": 0, "chat_id": 0, "user_id": 0}
    if _, err := h.rdb.XAdd(ctx, &redis.XAddArgs{Stream: h.cfg.BotStream, Values: fields}).Result(); err != nil {
        http.Error(w, "enqueue failed", 500); return
    }
    w.WriteHeader(200); _, _ = w.Write([]byte("ok"))
}
