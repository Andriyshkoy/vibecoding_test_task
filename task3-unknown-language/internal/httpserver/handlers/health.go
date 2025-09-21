package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
)

// HealthHandler serves liveness/readiness endpoints.
type HealthHandler struct {
	db *sql.DB
}

// NewHealthHandler constructs handler.
func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

// Liveness responds with 200 OK.
func (h *HealthHandler) Liveness(w http.ResponseWriter, _ *http.Request) error {
	util.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

// Readiness checks database connectivity.
func (h *HealthHandler) Readiness(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.db.PingContext(ctx); err != nil {
		util.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded"})
		return nil
	}
	util.WriteJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	return nil
}
