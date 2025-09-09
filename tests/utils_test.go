package tests

import (
    "testing"
    "socialgame/pkg/utils"
    "github.com/stretchr/testify/require"
)

func TestRandomToken(t *testing.T) {
    tk := utils.RandomToken(16)
    require.Len(t, tk, 32) // hex encoded
}

