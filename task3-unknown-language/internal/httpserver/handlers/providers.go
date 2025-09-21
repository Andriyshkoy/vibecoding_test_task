package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/dto"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// ProviderHandler exposes providers endpoints.
type ProviderHandler struct {
	service *services.ProviderService
}

// NewProviderHandler builds handler.
func NewProviderHandler(service *services.ProviderService) *ProviderHandler {
	return &ProviderHandler{service: service}
}

// Create handles POST /v1/providers.
func (h *ProviderHandler) Create(w http.ResponseWriter, r *http.Request) error {
	var req dto.CreateProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return errs.Wrap(errs.CodeInvalid, "invalid JSON body", err)
	}
	actor := util.AccessContextFrom(r.Context())
	provider, err := h.service.Create(r.Context(), actor, services.CreateProviderInput{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return err
	}
	resp := dto.ProviderResponse{
		ID:          provider.ID,
		Name:        provider.Name,
		Description: provider.Description,
		CreatedAt:   provider.CreatedAt.Format(time.RFC3339),
	}
	util.WriteJSON(w, http.StatusCreated, resp)
	return nil
}

// List handles GET /v1/providers.
func (h *ProviderHandler) List(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	limit := parseInt32Param(query.Get("limit"), 50)
	offset := parseInt32Param(query.Get("offset"), 0)

	providers, err := h.service.List(r.Context(), services.ListProvidersInput{
		Search: query.Get("search"),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return err
	}

	items := make([]dto.ProviderResponse, 0, len(providers))
	for _, p := range providers {
		items = append(items, dto.ProviderResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			CreatedAt:   p.CreatedAt.Format(time.RFC3339),
		})
	}
	util.WriteJSON(w, http.StatusOK, map[string]any{"items": items})
	return nil
}

// Get handles GET /v1/providers/{id}.
func (h *ProviderHandler) Get(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "provider id required")
	}
	provider, err := h.service.Get(r.Context(), id)
	if err != nil {
		return err
	}
	resp := dto.ProviderResponse{
		ID:          provider.ID,
		Name:        provider.Name,
		Description: provider.Description,
		CreatedAt:   provider.CreatedAt.Format(time.RFC3339),
	}
	util.WriteJSON(w, http.StatusOK, resp)
	return nil
}
