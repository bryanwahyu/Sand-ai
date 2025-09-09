package auth

import (
    "context"
    "errors"
    "time"

    "github.com/redis/go-redis/v9"
    "golang.org/x/crypto/bcrypt"
    dom "socialgame/internal/domain/user"
    "socialgame/pkg/config"
    "socialgame/pkg/utils"
)

type Service struct {
    users dom.Repository
    rdb   *redis.Client
    cfg   *config.Config
}

func NewService(users dom.Repository, rdb *redis.Client, cfg *config.Config) *Service {
    return &Service{users: users, rdb: rdb, cfg: cfg}
}

var ErrUnauthorized = errors.New("invalid credentials")

func (s *Service) Login(ctx context.Context, email, password string) (string, dom.ID, error) {
    u, err := s.users.GetByEmail(email)
    if err != nil {
        return "", 0, ErrUnauthorized
    }
    if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
        return "", 0, ErrUnauthorized
    }
    token := utils.RandomToken(32)
    key := "session:" + token
    if err := s.rdb.Set(ctx, key, u.ID, time.Duration(s.cfg.SessionTTLHours)*time.Hour).Err(); err != nil {
        return "", 0, err
    }
    return token, u.ID, nil
}

