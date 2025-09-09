package internal

import (
    "database/sql"
    "net/http"

    "github.com/gorilla/mux"
    httpSwagger "github.com/swaggo/http-swagger"
    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"

    appauth "socialgame/internal/application/auth"
    appbattle "socialgame/internal/application/battle"
    appgroup "socialgame/internal/application/group"
    appsocial "socialgame/internal/application/social"
    appleader "socialgame/internal/application/leaderboard"
    domainbattle "socialgame/internal/domain/battle"
    infra "socialgame/internal/infra/db/mysql"
    "socialgame/internal/infra/httpserver/handlers"
    "socialgame/internal/infra/httpserver/middleware"
    "socialgame/pkg/config"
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
    battleMgr := domainbattle.NewInMemoryManager()
    battleSvc := appbattle.NewService(battleMgr)
    socialSvc := appsocial.NewService(rdb)
    leaderSvc := appleader.NewService(rdb)

    // Handlers
    authH := handlers.NewAuthHandler(authSvc)
    groupH := handlers.NewGroupHandler(groupSvc)
    battleH := handlers.NewBattleHandler(battleSvc)
    socialH := handlers.NewSocialHandler(socialSvc)
    botH := handlers.NewBotHandler(groupSvc, battleSvc, leaderSvc)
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

    // Bot webhook (auth optional but beneficial)
    api.Handle("/bot/webhook", middleware.AuthRequired(rdb)(http.HandlerFunc(botH.Webhook))).Methods(http.MethodPost)

    // Health
    r.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200); _, _ = w.Write([]byte("ok")) })

    return r
}
