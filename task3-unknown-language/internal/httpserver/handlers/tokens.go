package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/dto"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// TokenHandler manages app token endpoints.
type TokenHandler struct {
	service *services.TokenService
}

// NewTokenHandler creates handler.
func NewTokenHandler(service *services.TokenService) *TokenHandler {
	return &TokenHandler{service: service}
}

// Create handles POST /v1/app-tokens.
func (h *TokenHandler) Create(w http.ResponseWriter, r *http.Request) error {
	var req dto.CreateTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return errs.Wrap(errs.CodeInvalid, "invalid JSON body", err)
	}
	actor := util.AccessContextFrom(r.Context())
	res, err := h.service.Create(r.Context(), actor, services.CreateTokenInput{
		Name:   req.Name,
		Scopes: req.Scopes,
	})
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusCreated, dto.CreateTokenResponse{
		Token:     dto.FromToken(res.Token),
		Plaintext: res.Plaintext,
	})
	return nil
}

// List handles GET /v1/app-tokens.
func (h *TokenHandler) List(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	limit := parseInt32Param(q.Get("limit"), 50)
	offset := parseInt32Param(q.Get("offset"), 0)
	includeRevoked := q.Get("include_revoked") == "true"

	tokens, err := h.service.List(r.Context(), repo.AppTokenFilter{
		IncludeRevoked: includeRevoked,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		return err
	}

	util.WriteJSON(w, http.StatusOK, map[string]any{"items": dto.FromTokens(tokens)})
	return nil
}

// Revoke handles POST /v1/app-tokens/{id}:revoke.
func (h *TokenHandler) Revoke(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "token id required")
	}
	actor := util.AccessContextFrom(r.Context())
	token, err := h.service.Revoke(r.Context(), actor, id)
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusOK, dto.FromToken(*token))
	return nil
}
