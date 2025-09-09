package middleware

import (
    "net"
    "net/http"
    "strconv"
    "time"

    "github.com/redis/go-redis/v9"
)

// Fixed-window limiter per IP and key.
func RateLimit(rdb *redis.Client, key string, limitPerMin int) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            ip, _, _ := net.SplitHostPort(r.RemoteAddr)
            if ip == "" { ip = r.Header.Get("X-Forwarded-For") }
            window := time.Now().UTC().Format("200601021504")
            rk := "rate:" + key + ":" + ip + ":" + window
            val, err := rdb.Incr(r.Context(), rk).Result()
            if err == nil && val == 1 {
                _ = rdb.Expire(r.Context(), rk, time.Minute).Err()
            }
            if err != nil || int(val) > limitPerMin {
                w.Header().Set("Retry-After", strconv.Itoa(60))
                http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

