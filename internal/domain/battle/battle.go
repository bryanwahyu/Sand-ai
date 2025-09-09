package battle

import (
    "sync"
    "time"
)

type ID string

type GroupRef struct {
    ID   int64
    Name string
}

type Action struct {
    UserID  int64
    Type    string
    Payload map[string]any
    Time    time.Time
}

type State struct {
    StartedAt time.Time
    Tick      int64
    GroupAHP  int
    GroupBHP  int
    Log       []string
    Done      bool
}

// Manager coordinates battles using goroutines and channels
type Manager interface {
    Start(a, b GroupRef) (ID, error)
    Submit(id ID, act Action) error
    State(id ID) (*State, error)
}

// InMemoryManager is a simple implementation using goroutines
type InMemoryManager struct {
    mu      sync.RWMutex
    battles map[ID]*battleLoop
}

type battleLoop struct {
    id   ID
    a, b GroupRef
    st   *State
    in   chan Action
    quit chan struct{}
}

func NewInMemoryManager() *InMemoryManager {
    return &InMemoryManager{battles: make(map[ID]*battleLoop)}
}

func (m *InMemoryManager) Start(a, b GroupRef) (ID, error) {
    id := ID(time.Now().Format("20060102T150405.000000000"))
    loop := &battleLoop{
        id:   id,
        a:    a,
        b:    b,
        st:   &State{StartedAt: time.Now(), GroupAHP: 100, GroupBHP: 100, Log: []string{}},
        in:   make(chan Action, 32),
        quit: make(chan struct{}),
    }
    m.mu.Lock()
    m.battles[id] = loop
    m.mu.Unlock()
    go loop.run()
    return id, nil
}

func (m *InMemoryManager) Submit(id ID, act Action) error {
    m.mu.RLock()
    bl, ok := m.battles[id]
    m.mu.RUnlock()
    if !ok {
        return ErrNotFound
    }
    select {
    case bl.in <- act:
        return nil
    default:
        return ErrBackpressure
    }
}

func (m *InMemoryManager) State(id ID) (*State, error) {
    m.mu.RLock()
    bl, ok := m.battles[id]
    m.mu.RUnlock()
    if !ok {
        return nil, ErrNotFound
    }
    return bl.snapshot(), nil
}

func (b *battleLoop) snapshot() *State {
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
            if b.st.Done {
                continue
            }
            // very simple combat: action type "attack" with side in payload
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

var (
    ErrNotFound     = &Err{Msg: "battle not found"}
    ErrBackpressure = &Err{Msg: "battle busy"}
)

type Err struct{ Msg string }

func (e *Err) Error() string { return e.Msg }

