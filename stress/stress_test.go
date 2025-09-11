package stress

import (
    "bytes"
    "context"
    "encoding/json"
    "net/http"
    "os"
    "sync"
    "testing"
    "time"

    "github.com/redis/go-redis/v9"
)

func TestSmokeStress(t *testing.T) {
    if os.Getenv("RUN_STRESS") == "" {
        t.Skip("set RUN_STRESS=1 to run stress test against localhost:8080")
    }
    base := "http://localhost:8080"
    rdb := redis.NewClient(&redis.Options{Addr: getenv("REDIS_ADDR", "127.0.0.1:6379")})
    ctx := context.Background()

    // Prepare 1000 sessions
    users := 1000
    tokens := make([]string, users)
    for i := 0; i < users; i++ {
        tok := randToken(24)
        tokens[i] = tok
        if err := rdb.Set(ctx, "session:"+tok, i+1, 2*time.Hour).Err(); err != nil {
            t.Fatalf("set session: %v", err)
        }
    }

    client := &http.Client{Timeout: 5 * time.Second}

    // 500 concurrent /battle/start
    t.Log("running 500 concurrent /battle/start")
    wg := sync.WaitGroup{}
    start := time.Now()
    errs := int32(0)
    for i := 0; i < 500; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            payload := map[string]any{"groupAId": i + 1, "groupBId": i + 10001}
            b, _ := json.Marshal(payload)
            req, _ := http.NewRequest(http.MethodPost, base+"/v1/battles", bytes.NewReader(b))
            req.Header.Set("Authorization", "Bearer "+tokens[i%users])
            req.Header.Set("Content-Type", "application/json")
            if resp, err := client.Do(req); err != nil || resp.StatusCode >= 300 {
                errs++
            }
        }(i)
    }
    wg.Wait()
    dur := time.Since(start)
    t.Logf("/battle/start: 500 req in %s, errs=%d", dur, errs)

    // 300 webhook POSTs (local)
    t.Log("running 300 webhook posts")
    wg = sync.WaitGroup{}
    start = time.Now()
    for i := 0; i < 300; i++ {
        wg.Add(1)
        go func(i int) {
            defer wg.Done()
            payload := map[string]any{"text": "/rank 2025Q3"}
            b, _ := json.Marshal(payload)
            req, _ := http.NewRequest(http.MethodPost, base+"/v1/bot/local-webhook", bytes.NewReader(b))
            req.Header.Set("Content-Type", "application/json")
            if resp, err := client.Do(req); err != nil || resp.StatusCode >= 300 {
                errs++
            }
        }(i)
    }
    wg.Wait()
    dur = time.Since(start)
    t.Logf("/bot/local-webhook: 300 req in %s", dur)
}

func getenv(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }

func randToken(n int) string {
    const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
    b := make([]byte, n)
    for i := range b {
        b[i] = letters[int(time.Now().UnixNano()+int64(i))%len(letters)]
    }
    return string(b)
}

