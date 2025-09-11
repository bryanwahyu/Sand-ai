package main

//go:generate go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/api/main.go -o docs

import (
    "context"
    "database/sql"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"
    "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
    _ "socialgame/docs"

    "socialgame/internal/infra/db/mysql"
    redisinfr "socialgame/internal/infra/db/redis"
    "socialgame/internal/infra/httpserver"
    httpiface "socialgame/internal"
    "socialgame/pkg/config"
    "socialgame/internal/observability"
)

func main() {
    // Load configuration
    cfg := config.Load()

    logger := httpserver.NewLogger()
    defer logger.Sync()

    // MySQL
    db, err := mysql.NewDB(cfg)
    if err != nil { logger.Sugar().Fatalw("failed to create mysql handle", "error", err) }
    waitForMySQL(db, logger)
    defer db.Close()

    // Optional basic migrations
    if os.Getenv("MIGRATE") == "1" {
        if err := mysql.RunMigrations(db, "migrations"); err != nil { logger.Sugar().Fatalw("migration failed", "error", err) }
    }

    // Redis
    rdb := redisinfr.NewClient(cfg)
    waitForRedis(rdb, logger)
    defer rdb.Close()

    // Observability: tracing
    shutdown, err := observability.InitTracing(context.Background(), "sand-ai-api")
    if err != nil { logger.Sugar().Warnw("trace init failed", "error", err) }
    defer func(){ _ = shutdown(context.Background()) }()

    // HTTP server
    router := httpiface.NewRouter(cfg, logger, db, rdb)
    handler := otelhttp.NewHandler(router, "http.server")

    srv := &http.Server{
        Addr:              fmt.Sprintf(":%d", cfg.Port),
        Handler:           handler,
        ReadHeaderTimeout: 5 * time.Second,
        ReadTimeout:       10 * time.Second,
        WriteTimeout:      15 * time.Second,
        IdleTimeout:       60 * time.Second,
    }

    go func() {
        logger.Sugar().Infow("server starting", "port", cfg.Port)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Sugar().Fatalw("listen failed", "error", err)
        }
    }()

    // graceful shutdown
    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Printf("server shutdown error: %v", err)
    }
}

// zapErr avoids importing zap here; router already holds logger
func zapErr(err error) []interface{} { return []interface{}{"error", err} }

func waitForMySQL(db *sql.DB, logger *zap.Logger) {
    // Wait for MySQL to be reachable (useful in Docker compose starts)
    const maxAttempts = 60
    for i := 1; i <= maxAttempts; i++ {
        if err := db.Ping(); err == nil {
            if i > 1 { logger.Sugar().Infow("mysql became ready", "attempt", i) }
            return
        } else {
            logger.Sugar().Infow("waiting for mysql...", "attempt", i)
            time.Sleep(1 * time.Second)
        }
    }
    logger.Sugar().Fatalw("mysql not reachable after retries")
}

func waitForRedis(rdb *redis.Client, logger *zap.Logger) {
    const maxAttempts = 60
    ctx := context.Background()
    for i := 1; i <= maxAttempts; i++ {
        if err := rdb.Ping(ctx).Err(); err == nil {
            if i > 1 { logger.Sugar().Infow("redis became ready", "attempt", i) }
            return
        } else {
            logger.Sugar().Infow("waiting for redis...", "attempt", i)
            time.Sleep(1 * time.Second)
        }
    }
    logger.Sugar().Fatalw("redis not reachable after retries")
}
