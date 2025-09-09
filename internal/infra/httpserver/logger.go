package httpserver

import (
    "go.uber.org/zap"
)

func NewLogger() *zap.Logger {
    cfg := zap.NewProductionConfig()
    logger, err := cfg.Build()
    if err != nil {
        panic(err)
    }
    return logger
}
