// Package handlers exposes HTTP endpoint handlers.
package handlers

import (
	"net/http"
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/dto"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
)

// AuditHandler exposes audit endpoints.
type AuditHandler struct {
	service *services.AuditService
}

// NewAuditHandler constructs handler.
func NewAuditHandler(service *services.AuditService) *AuditHandler {
	return &AuditHandler{service: service}
}

// List handles GET /v1/audit.
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	limit := parseInt32Param(q.Get("limit"), 50)
	offset := parseInt32Param(q.Get("offset"), 0)

	var from *time.Time
	if v := q.Get("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			from = &t
		}
	}
	var to *time.Time
	if v := q.Get("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			to = &t
		}
	}

	entries, err := h.service.List(r.Context(), repo.AuditFilter{
		Actor:      q.Get("actor"),
		Action:     q.Get("action"),
		TargetType: q.Get("target_type"),
		TargetID:   q.Get("target_id"),
		From:       from,
		To:         to,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		return err
	}

	util.WriteJSON(w, http.StatusOK, map[string]any{"items": dto.FromAudits(entries)})
	return nil
}
