package tests

import (
    "testing"
    "time"

    dom "socialgame/internal/domain/battle"
    "github.com/stretchr/testify/require"
)

func TestBattleFlow(t *testing.T) {
    mgr := dom.NewInMemoryManager()
    id, err := mgr.Start(dom.GroupRef{ID: 1, Name: "A"}, dom.GroupRef{ID: 2, Name: "B"})
    require.NoError(t, err)

    // submit a few actions
    require.NoError(t, mgr.Submit(id, dom.Action{UserID: 1, Type: "attack", Payload: map[string]any{"side": "A"}}))
    require.NoError(t, mgr.Submit(id, dom.Action{UserID: 2, Type: "attack", Payload: map[string]any{"side": "B"}}))

    time.Sleep(250 * time.Millisecond)
    st, err := mgr.State(id)
    require.NoError(t, err)
    require.GreaterOrEqual(t, 100, st.GroupAHP)
    require.GreaterOrEqual(t, 100, st.GroupBHP)
}

