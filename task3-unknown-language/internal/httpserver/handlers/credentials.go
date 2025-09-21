package handlers

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/dto"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// CredentialHandler exposes credential endpoints.
type CredentialHandler struct {
	service *services.CredentialService
}

// NewCredentialHandler builds handler.
func NewCredentialHandler(service *services.CredentialService) *CredentialHandler {
	return &CredentialHandler{service: service}
}

// Create handles POST /v1/credentials.
func (h *CredentialHandler) Create(w http.ResponseWriter, r *http.Request) error {
	var req dto.CreateCredentialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return errs.Wrap(errs.CodeInvalid, "invalid JSON body", err)
	}
	actor := util.AccessContextFrom(r.Context())
	cred, err := h.service.Create(r.Context(), actor, services.CreateCredentialInput{
		ProviderID:   req.ProviderID,
		Env:          req.Env,
		KeyName:      req.KeyName,
		Value:        req.Value,
		Tags:         req.Tags,
		ExpiresAt:    req.ExpiresAt,
		RotationHint: req.RotationHint,
	})
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusCreated, dto.FromCredential(*cred))
	return nil
}

// List handles GET /v1/credentials.
func (h *CredentialHandler) List(w http.ResponseWriter, r *http.Request) error {
	q := r.URL.Query()
	limit := parseInt32Param(q.Get("limit"), 50)
	offset := parseInt32Param(q.Get("offset"), 0)

	var exp *int32
	if v := q.Get("expiring_in_days"); v != "" {
		parsed := parseInt32Param(v, 0)
		if parsed <= 0 {
			return errs.New(errs.CodeInvalid, "expiring_in_days must be positive")
		}
		exp = &parsed
	}
	includeRevoked := q.Get("include_revoked") == "true"

	creds, err := h.service.List(r.Context(), services.ListCredentialsInput{
		ProviderID:     q.Get("provider_id"),
		Env:            q.Get("env"),
		Tag:            q.Get("tag"),
		ExpiringInDays: exp,
		IncludeRevoked: includeRevoked,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		return err
	}

	resp := map[string]any{
		"items": dto.FromCredentials(creds),
	}
	util.WriteJSON(w, http.StatusOK, resp)
	return nil
}

// Get handles GET /v1/credentials/{id}.
func (h *CredentialHandler) Get(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "credential id required")
	}
	cred, err := h.service.Get(r.Context(), id)
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusOK, dto.FromCredential(*cred))
	return nil
}

// Update handles PUT /v1/credentials/{id}.
func (h *CredentialHandler) Update(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "credential id required")
	}
	var req dto.UpdateCredentialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return errs.Wrap(errs.CodeInvalid, "invalid JSON body", err)
	}
	actor := util.AccessContextFrom(r.Context())
	cred, err := h.service.Update(r.Context(), actor, services.UpdateCredentialInput{
		CredentialID: id,
		MaskHint:     req.MaskHint,
		ExpiresAt:    req.ExpiresAt,
		Tags:         req.Tags,
		RotationHint: req.RotationHint,
	})
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusOK, dto.FromCredential(*cred))
	return nil
}

// Rotate handles POST /v1/credentials/{id}:rotate.
func (h *CredentialHandler) Rotate(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "credential id required")
	}
	var req dto.RotateCredentialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return errs.Wrap(errs.CodeInvalid, "invalid JSON body", err)
	}
	actor := util.AccessContextFrom(r.Context())
	cred, err := h.service.Rotate(r.Context(), actor, services.RotateCredentialInput{
		CredentialID: id,
		Value:        req.Value,
		RotationHint: req.RotationHint,
	})
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusOK, dto.FromCredential(*cred))
	return nil
}

// Revoke handles POST /v1/credentials/{id}:revoke.
func (h *CredentialHandler) Revoke(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "credential id required")
	}
	actor := util.AccessContextFrom(r.Context())
	cred, err := h.service.Revoke(r.Context(), actor, id)
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusOK, dto.FromCredential(*cred))
	return nil
}

// Reveal handles POST /v1/credentials/{id}:reveal.
func (h *CredentialHandler) Reveal(w http.ResponseWriter, r *http.Request) error {
	id := chi.URLParam(r, "id")
	if id == "" {
		return errs.New(errs.CodeInvalid, "credential id required")
	}
	var req dto.RevealCredentialRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return errs.Wrap(errs.CodeInvalid, "invalid JSON body", err)
	}
	actor := util.AccessContextFrom(r.Context())
	res, err := h.service.Reveal(r.Context(), actor, id, req.Reason)
	if err != nil {
		return err
	}
	util.WriteJSON(w, http.StatusOK, dto.RevealCredentialResponse{
		Credential: dto.FromCredential(res.Credential),
		Value:      res.Value,
	})
	return nil
}
