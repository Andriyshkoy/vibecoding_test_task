// Package httpserver wires routing and HTTP middleware stack.
package httpserver

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimid "github.com/go-chi/chi/v5/middleware"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/handlers"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/middleware"
	"github.com/andriyshkoy/apikeys-vault/internal/observability"
)

// RouterConfig collects http router dependencies.
type RouterConfig struct {
	Logger            *slog.Logger
	Metrics           *observability.Metrics
	RequestIDHeader   string
	ProviderHandler   *handlers.ProviderHandler
	CredentialHandler *handlers.CredentialHandler
	TokenHandler      *handlers.TokenHandler
	AuditHandler      *handlers.AuditHandler
	HealthHandler     *handlers.HealthHandler
	MetricsHandler    http.Handler
	MaxBodyBytes      int64
}

// NewRouter wires chi router with handlers.
func NewRouter(cfg RouterConfig) http.Handler {
	r := chi.NewRouter()

	maxBody := cfg.MaxBodyBytes
	if maxBody <= 0 {
		maxBody = 1 << 20 // 1 MiB default
	}

	r.Use(middleware.RequestID(cfg.RequestIDHeader))
	r.Use(chimid.RealIP)
	r.Use(chimid.Timeout(30 * time.Second))
	r.Use(chimid.Recoverer)
	r.Use(middleware.AccessContext())
	r.Use(middleware.Metrics(cfg.Metrics))
	r.Use(middleware.Logging(cfg.Logger))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
			next.ServeHTTP(w, r)
		})
	})

	wrap := func(h middleware.HandlerFunc) http.HandlerFunc {
		return middleware.ErrorHandler(cfg.Logger, h)
	}

	r.Get("/healthz", wrap(cfg.HealthHandler.Liveness))
	r.Get("/readyz", wrap(cfg.HealthHandler.Readiness))

	if cfg.MetricsHandler != nil {
		r.Method(http.MethodGet, "/metrics", cfg.MetricsHandler)
	}

	r.Route("/v1", func(r chi.Router) {
		r.Route("/providers", func(r chi.Router) {
			r.Post("/", wrap(cfg.ProviderHandler.Create))
			r.Get("/", wrap(cfg.ProviderHandler.List))
			r.Get("/{id}", wrap(cfg.ProviderHandler.Get))
		})

		r.Route("/credentials", func(r chi.Router) {
			r.Post("/", wrap(cfg.CredentialHandler.Create))
			r.Get("/", wrap(cfg.CredentialHandler.List))
			r.Get("/{id}", wrap(cfg.CredentialHandler.Get))
			r.Put("/{id}", wrap(cfg.CredentialHandler.Update))
			r.Post("/{id}:rotate", wrap(cfg.CredentialHandler.Rotate))
			r.Post("/{id}:revoke", wrap(cfg.CredentialHandler.Revoke))
			r.Post("/{id}:reveal", wrap(cfg.CredentialHandler.Reveal))
		})

		r.Route("/app-tokens", func(r chi.Router) {
			r.Post("/", wrap(cfg.TokenHandler.Create))
			r.Get("/", wrap(cfg.TokenHandler.List))
			r.Post("/{id}:revoke", wrap(cfg.TokenHandler.Revoke))
		})

		r.Get("/audit", wrap(cfg.AuditHandler.List))
	})

	return r
}
