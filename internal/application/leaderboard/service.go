package leaderboard

import (
    "context"

    "github.com/redis/go-redis/v9"
    dom "socialgame/internal/domain/leaderboard"
)

type Service struct{ rdb *redis.Client }

func NewService(rdb *redis.Client) *Service { return &Service{rdb: rdb} }

func (s *Service) Top(season string, limit int) ([]dom.Entry, error) {
    ctx := context.Background()
    key := "lb:" + season
    zs, err := s.rdb.ZRevRangeWithScores(ctx, key, 0, int64(limit-1)).Result()
    if err != nil { return nil, err }
    res := make([]dom.Entry, 0, len(zs))
    for i, z := range zs {
        var uid int64
        switch v := z.Member.(type) {
        case string:
            uid, _ = toInt64(v)
        case []byte:
            uid, _ = toInt64(string(v))
        }
        res = append(res, dom.Entry{UserID: uid, Score: z.Score, Rank: int64(i + 1)})
    }
    return res, nil
}

func toInt64(s string) (int64, bool) {
    var n int64
    for i := 0; i < len(s); i++ {
        c := s[i]
        if c < '0' || c > '9' { return 0, false }
        n = n*10 + int64(c-'0')
    }
    return n, true
}

