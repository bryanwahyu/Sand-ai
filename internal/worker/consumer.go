package worker

import (
    "context"
    "strconv"
    "strings"
    "time"

    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"

    appbattle "socialgame/internal/application/battle"
    appgroup "socialgame/internal/application/group"
    appleader "socialgame/internal/application/leaderboard"
    dom "socialgame/internal/domain/battle"
    domgrp "socialgame/internal/domain/group"
    "socialgame/internal/observability"
)

type Consumer struct {
    rdb     *redis.Client
    stream  string
    group   string
    name    string
    log     *zap.Logger
    groups  *appgroup.Service
    battles *appbattle.Service
    lb      *appleader.Service
}

func NewConsumer(rdb *redis.Client, stream, group, name string, log *zap.Logger, g *appgroup.Service, b *appbattle.Service, l *appleader.Service) *Consumer {
    return &Consumer{rdb: rdb, stream: stream, group: group, name: name, log: log, groups: g, battles: b, lb: l}
}

func (c *Consumer) Start(ctx context.Context) {
    // Ensure group exists (from beginning of stream)
    _ = c.rdb.XGroupCreateMkStream(ctx, c.stream, c.group, "0").Err()
    go c.loop(ctx)
}

func (c *Consumer) loop(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
        }
        // BLOCK for up to 1s
        res, err := c.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
            Group:    c.group,
            Consumer: c.name,
            Streams:  []string{c.stream, ">"},
            Count:    50,
            Block:    time.Second,
        }).Result()
        if err == redis.Nil {
            continue
        }
        if err != nil {
            // Auto-create group if missing
            if strings.Contains(err.Error(), "NOGROUP") {
                if gerr := c.rdb.XGroupCreateMkStream(ctx, c.stream, c.group, "0").Err(); gerr != nil {
                    c.log.Sugar().Warnw("xgroup create failed", "error", gerr)
                } else {
                    c.log.Sugar().Infow("created consumer group", "stream", c.stream, "group", c.group)
                }
            } else {
                c.log.Sugar().Warnw("xreadgroup error", "error", err)
            }
            time.Sleep(200 * time.Millisecond)
            continue
        }
        for _, s := range res {
            for _, m := range s.Messages {
                c.handle(ctx, m)
                observability.WorkerProcessed.Inc()
                // ack regardless to avoid redelivery storms for demo
                _ = c.rdb.XAck(ctx, c.stream, c.group, m.ID).Err()
            }
        }
    }
}

func (c *Consumer) handle(ctx context.Context, m redis.XMessage) {
    text := getStr(m, "text")
    parts := strings.Fields(text)
    if len(parts) == 0 { return }
    cmd := strings.TrimPrefix(parts[0], "/")
    switch cmd {
    case "join":
        if len(parts) < 2 { return }
        gid, _ := strconv.ParseInt(parts[1], 10, 64)
        // user id may be present
        uid, _ := strconv.ParseInt(getStr(m, "user_id"), 10, 64)
        _ = c.groups.Join(domgrp.ID(gid), uid)
    case "rank":
        season := "current"
        if len(parts) >= 2 { season = parts[1] }
        _, _ = c.lb.Top(season, 5)
    case "battle":
        if len(parts) < 3 { return }
        a, _ := strconv.ParseInt(parts[1], 10, 64)
        b, _ := strconv.ParseInt(parts[2], 10, 64)
        _, _ = c.battles.Start(dom.GroupRef{ID: a}, dom.GroupRef{ID: b})
    default:
        // ignore
    }
}

func getStr(m redis.XMessage, key string) string {
    if v, ok := m.Values[key]; ok {
        switch t := v.(type) {
        case string:
            return t
        case int64:
            return strconv.FormatInt(t, 10)
        case int:
            return strconv.Itoa(t)
        case float64:
            return strconv.FormatFloat(t, 'f', 0, 64)
        }
    }
    return ""
}
