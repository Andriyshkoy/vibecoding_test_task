// Package app composes all layers into a runnable application.
package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/andriyshkoy/apikeys-vault/internal/config"
	dbpackage "github.com/andriyshkoy/apikeys-vault/internal/db"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/handlers"
	"github.com/andriyshkoy/apikeys-vault/internal/observability"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/internal/services/crypto"
	"github.com/andriyshkoy/apikeys-vault/pkg/validate"
)

// App wires all layers and manages lifecycle.
type App struct {
	cfg     *config.Config
	logger  *slog.Logger
	metrics *observability.Metrics
	db      *sql.DB
	server  *http.Server
}

// New constructs application with dependencies.
func New(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*App, error) {
	metrics := observability.NewMetrics(cfg.Metrics.Enabled)

	validator := validate.Validator()
	if err := services.RegisterValidations(validator); err != nil {
		return nil, fmt.Errorf("register validations: %w", err)
	}

	cryptoManager, err := crypto.NewManagerFromString(cfg.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("create crypto manager: %w", err)
	}

	db, err := dbpackage.Open(ctx, dbpackage.Options{
		Path:            cfg.Database.Path,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
		BusyTimeout:     cfg.Database.BusyTimeout,
	})
	if err != nil {
		return nil, err
	}

	if cfg.Database.RunMigrations {
		if err := dbpackage.ApplyMigrations(db); err != nil {
			_ = db.Close()
			return nil, err
		}
	}

	store := repo.New(db)

	clock := services.NewClock()

	credService := services.NewCredentialService(store, cryptoManager, validator, clock, metrics)
	providerService := services.NewProviderService(store, validator)
	tokenService := services.NewTokenService(store, validator)
	auditService := services.NewAuditService(store)

	if cfg.InitialAdminToken != "" {
		if err := tokenService.Bootstrap(ctx, "bootstrap-admin", cfg.InitialAdminToken, []string{"read:credentials"}); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("bootstrap token: %w", err)
		}
	}

	providerHandler := handlers.NewProviderHandler(providerService)
	credentialHandler := handlers.NewCredentialHandler(credService)
	tokenHandler := handlers.NewTokenHandler(tokenService)
	auditHandler := handlers.NewAuditHandler(auditService)
	healthHandler := handlers.NewHealthHandler(db)

	router := httpserver.NewRouter(httpserver.RouterConfig{
		Logger:            logger,
		Metrics:           metrics,
		RequestIDHeader:   cfg.Security.RequestIDHeader,
		ProviderHandler:   providerHandler,
		CredentialHandler: credentialHandler,
		TokenHandler:      tokenHandler,
		AuditHandler:      auditHandler,
		HealthHandler:     healthHandler,
		MetricsHandler:    metrics.Handler(),
		MaxBodyBytes:      cfg.Server.MaxBodyBytes,
	})

	httpServer := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.ReadTimeout,
	}

	return &App{cfg: cfg, logger: logger, metrics: metrics, db: db, server: httpServer}, nil
}

// Run starts HTTP server and blocks until context cancelled.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		a.logger.Info("http server starting", slog.String("addr", a.server.Addr))
		errCh <- a.server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		a.logger.Info("shutdown initiated")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.Server.ShutdownTimeout)
		defer cancel()
		if err := a.server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("http shutdown: %w", err)
		}
		return nil
	case err := <-errCh:
		if err == nil || err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}

// Close releases resources.
func (a *App) Close() error {
	if a.db != nil {
		return a.db.Close()
	}
	return nil
}
