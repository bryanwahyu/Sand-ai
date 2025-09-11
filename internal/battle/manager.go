package battle

import (
    "context"
    "encoding/json"
    "hash/fnv"
    "sync"
    "time"

    "github.com/redis/go-redis/v9"
    dom "socialgame/internal/domain/battle"
)

// ShardedManager routes battles to N in-memory shards and persists periodic
// snapshots to Redis for fast recovery.
type ShardedManager struct {
    shards []*shard
    rdb    *redis.Client
    ttl    time.Duration
}

type shard struct {
    mu      sync.RWMutex
    battles map[dom.ID]*battleLoop
}

// NewShardedManager creates a battle manager with n shards and snapshot TTL.
func NewShardedManager(n int, rdb *redis.Client, snapshotTTL time.Duration) *ShardedManager {
    if n <= 0 { n = 1 }
    sm := &ShardedManager{shards: make([]*shard, n), rdb: rdb, ttl: snapshotTTL}
    for i := 0; i < n; i++ { sm.shards[i] = &shard{battles: make(map[dom.ID]*battleLoop)} }
    return sm
}

func (m *ShardedManager) shardFor(id dom.ID) *shard {
    if len(m.shards) == 1 { return m.shards[0] }
    h := fnv.New32a()
    _, _ = h.Write([]byte(id))
    idx := int(h.Sum32()) % len(m.shards)
    if idx < 0 { idx = -idx }
    return m.shards[idx]
}

func (m *ShardedManager) Start(a, b dom.GroupRef) (dom.ID, error) {
    id := dom.ID(time.Now().UTC().Format("20060102T150405.000000000"))
    s := m.shardFor(id)
    loop := &battleLoop{
        id:   id,
        a:    a,
        b:    b,
        st:   &dom.State{StartedAt: time.Now().UTC(), GroupAHP: 100, GroupBHP: 100, Log: []string{}},
        in:   make(chan dom.Action, 64),
        quit: make(chan struct{}),
    }
    s.mu.Lock()
    s.battles[id] = loop
    s.mu.Unlock()
    go loop.run()
    // start snapshotter
    go m.snapshotter(loop)
    return id, nil
}

func (m *ShardedManager) Submit(id dom.ID, act dom.Action) error {
    s := m.shardFor(id)
    s.mu.RLock()
    bl, ok := s.battles[id]
    s.mu.RUnlock()
    if !ok { return dom.ErrNotFound }
    select {
    case bl.in <- act:
        return nil
    default:
        return dom.ErrBackpressure
    }
}

func (m *ShardedManager) State(id dom.ID) (*dom.State, error) {
    s := m.shardFor(id)
    s.mu.RLock()
    bl, ok := s.battles[id]
    s.mu.RUnlock()
    if ok {
        return bl.snapshot(), nil
    }
    // Fallback: try to load last snapshot from Redis
    ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
    defer cancel()
    key := "battle:" + string(id)
    data, err := m.rdb.Get(ctx, key).Bytes()
    if err != nil { return nil, dom.ErrNotFound }
    var st dom.State
    if json.Unmarshal(data, &st) != nil { return nil, dom.ErrNotFound }
    return &st, nil
}

func (m *ShardedManager) snapshotter(b *battleLoop) {
    t := time.NewTicker(1 * time.Second)
    defer t.Stop()
    key := "battle:" + string(b.id)
    ctx := context.Background()
    for {
        select {
        case <-b.quit:
            st := b.snapshot()
            if buf, err := json.Marshal(st); err == nil {
                _ = m.rdb.Set(ctx, key, buf, m.ttl).Err()
            }
            return
        case <-t.C:
            st := b.snapshot()
            if buf, err := json.Marshal(st); err == nil {
                _ = m.rdb.Set(ctx, key, buf, m.ttl).Err()
            }
        }
    }
}

// local battle loop implementation used by this manager
type battleLoop struct {
    id   dom.ID
    a, b dom.GroupRef
    st   *dom.State
    in   chan dom.Action
    quit chan struct{}
}

func (b *battleLoop) snapshot() *dom.State {
    st := *b.st
    st.Log = append([]string(nil), b.st.Log...)
    return &st
}

func (b *battleLoop) run() {
    ticker := time.NewTicker(200 * time.Millisecond)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            if b.st.Done {
                close(b.quit)
                return
            }
            b.st.Tick++
        case act := <-b.in:
            if b.st.Done { continue }
            side, _ := act.Payload["side"].(string)
            dmg := 5
            if side == "A" {
                b.st.GroupBHP -= dmg
                b.st.Log = append(b.st.Log, "A attacks B for 5")
            } else {
                b.st.GroupAHP -= dmg
                b.st.Log = append(b.st.Log, "B attacks A for 5")
            }
            if b.st.GroupAHP <= 0 || b.st.GroupBHP <= 0 {
                b.st.Done = true
                b.st.Log = append(b.st.Log, "Battle finished")
            }
        }
    }
}
