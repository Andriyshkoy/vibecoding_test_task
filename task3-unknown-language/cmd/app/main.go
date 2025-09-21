// Binary main packages the API Keys Vault HTTP server.
package main

import (
	"context"
	"log"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/andriyshkoy/apikeys-vault/internal/app"
	"github.com/andriyshkoy/apikeys-vault/internal/config"
	"github.com/andriyshkoy/apikeys-vault/internal/observability"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger := observability.NewLogger(cfg.Environment)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	application, err := app.New(ctx, cfg, logger)
	if err != nil {
		logger.Error("init app", slog.Any("error", err))
		log.Fatalf("init app: %v", err)
	}
	defer application.Close()

	if err := application.Run(ctx); err != nil {
		logger.Error("shutdown with error", slog.Any("error", err))
		log.Fatalf("run app: %v", err)
	}
}
