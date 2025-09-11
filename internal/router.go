package internal

import (
    "context"
    "database/sql"
    "net/http"
    "time"

    "github.com/gorilla/mux"
    httpSwagger "github.com/swaggo/http-swagger"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    "github.com/prometheus/client_golang/prometheus/promhttp"

    appauth "socialgame/internal/application/auth"
    appbattle "socialgame/internal/application/battle"
    appgroup "socialgame/internal/application/group"
    appsocial "socialgame/internal/application/social"
    appleader "socialgame/internal/application/leaderboard"
    // domainbattle "socialgame/internal/domain/battle"
    battlemgr "socialgame/internal/battle"
    infra "socialgame/internal/infra/db/mysql"
    "socialgame/internal/infra/httpserver/handlers"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/config"
    "socialgame/internal/webhook"
    "socialgame/internal/worker"
)

func NewRouter(cfg *config.Config, logger *zap.Logger, db *sql.DB, rdb *redis.Client) http.Handler {
    r := mux.NewRouter()
    _ = logger

    // Swagger route (requires swag docs generated)
    r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

    // Repositories and services
    userRepo := infra.NewUserRepo(db)
    groupRepo := infra.NewGroupRepo(db)
    authSvc := appauth.NewService(userRepo, rdb, cfg)
    groupSvc := appgroup.NewService(groupRepo)
    // Sharded battle manager with Redis snapshots
    battleMgr := battlemgr.NewShardedManager(cfg.BattleShardCount, rdb, 10*time.Minute)
    battleSvc := appbattle.NewService(battleMgr)
    socialSvc := appsocial.NewService(rdb)
    leaderSvc := appleader.NewService(rdb)

    // Handlers
    authH := handlers.NewAuthHandler(authSvc)
    groupH := handlers.NewGroupHandler(groupSvc)
    battleH := handlers.NewBattleHandler(battleSvc)
    socialH := handlers.NewSocialHandler(socialSvc)
    // legacy synchronous bot handler kept for reference (unused)
    _ = handlers.NewBotHandler
    wh := webhook.NewHandler(cfg, rdb, logger)
    lbH := handlers.NewLeaderboardHandler(leaderSvc)

    api := r.PathPrefix("/v1").Subrouter()

    // Auth (rate-limited)
    r.Handle("/v1/auth/login", middleware.RateLimit(rdb, "login", cfg.RateLoginPerMin)(http.HandlerFunc(authH.Login))).Methods(http.MethodPost)

    // Groups (auth required)
    g := api.PathPrefix("/groups").Subrouter()
    g.Use(middleware.AuthRequired(rdb))
    g.HandleFunc("", groupH.Create).Methods(http.MethodPost)
    g.HandleFunc("/{id:[0-9]+}/join", groupH.Join).Methods(http.MethodPost)
    g.HandleFunc("/{id:[0-9]+}", groupH.Get).Methods(http.MethodGet)

    // Battles (auth required)
    b := api.PathPrefix("/battles").Subrouter()
    b.Use(middleware.AuthRequired(rdb))
    b.HandleFunc("", battleH.Start).Methods(http.MethodPost)
    b.HandleFunc("/{id}", battleH.Get).Methods(http.MethodGet)
    b.HandleFunc("/{id}/actions", battleH.Action).Methods(http.MethodPost)

    // Social (auth required)
    s := api.PathPrefix("/social").Subrouter()
    s.Use(middleware.AuthRequired(rdb))
    s.HandleFunc("/gifts", socialH.Gift).Methods(http.MethodPost)
    s.HandleFunc("/help", socialH.Help).Methods(http.MethodPost)

    // Leaderboard
    api.HandleFunc("/leaderboard/global", lbH.Global).Methods(http.MethodGet)

    // Bot webhook: validate secret + enqueue to stream
    api.HandleFunc("/bot/webhook", wh.Webhook).Methods(http.MethodPost)
    // Local testing webhook (no Telegram headers)
    api.HandleFunc("/bot/local-webhook", wh.LocalWebhook).Methods(http.MethodPost)

    // Prometheus metrics
    r.Handle("/metrics", promhttp.Handler())

    // Health
    r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("ok")) })

    // Start worker consumer if enabled
    if cfg.WorkerEnabled {
        cons := worker.NewConsumer(rdb, cfg.BotStream, "bot-workers", "app-1", logger, groupSvc, battleSvc, leaderSvc)
        cons.Start(context.Background())
    }

    return r
}
