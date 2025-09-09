package middleware

import (
    "context"
    "net/http"
    "strings"

    "github.com/redis/go-redis/v9"
)

type contextKey string

const ContextUserID contextKey = "userID"

func AuthRequired(rdb *redis.Client) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            h := r.Header.Get("Authorization")
            if h == "" || !strings.HasPrefix(h, "Bearer ") {
                http.Error(w, "missing token", http.StatusUnauthorized)
                return
            }
            token := strings.TrimPrefix(h, "Bearer ")
            uid, err := rdb.Get(r.Context(), "session:"+token).Result()
            if err != nil {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }
            ctx := context.WithValue(r.Context(), ContextUserID, uid)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

