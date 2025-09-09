package redis

import (
    "github.com/redis/go-redis/v9"
    "socialgame/pkg/config"
)

func NewClient(cfg *config.Config) *redis.Client {
    return redis.NewClient(&redis.Options{
        Addr:     cfg.RedisAddr,
        Password: cfg.RedisPassword,
        DB:       cfg.RedisDB,
    })
}
