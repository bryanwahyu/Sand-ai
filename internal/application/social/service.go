package social

import (
    "context"
    "time"

    "github.com/redis/go-redis/v9"
)

type Service struct{ rdb *redis.Client }

func NewService(rdb *redis.Client) *Service { return &Service{rdb: rdb} }

// Cooldowns: gift:{from}:{to} and help:{user}
func (s *Service) SendGift(ctx context.Context, from, to int64, item string) error {
    key := keyGift(from, to)
    if ok, _ := s.rdb.SetNX(ctx, key, item, 1*time.Hour).Result(); !ok {
        return ErrCooldown
    }
    return nil
}

func (s *Service) RequestHelp(ctx context.Context, user int64, topic string) error {
    key := keyHelp(user)
    if ok, _ := s.rdb.SetNX(ctx, key, topic, 10*time.Minute).Result(); !ok {
        return ErrCooldown
    }
    return nil
}

func keyGift(from, to int64) string { return "gift:" + itoa(from) + ":" + itoa(to) }
func keyHelp(user int64) string     { return "help:" + itoa(user) }

func itoa(n int64) string { return fmtInt(n) }

// tiny formatter without strconv to keep deps light in this file
func fmtInt(n int64) string {
    if n == 0 { return "0" }
    neg := n < 0
    if neg { n = -n }
    var b [20]byte
    i := len(b)
    for n > 0 { i--; b[i] = byte('0' + n%10); n/=10 }
    if neg { i--; b[i] = '-' }
    return string(b[i:])
}

var ErrCooldown = &Err{Msg: "cooldown active"}
type Err struct{ Msg string }
func (e *Err) Error() string { return e.Msg }

