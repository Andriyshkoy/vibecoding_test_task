package dto

import (
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
)

// CreateTokenRequest describes payload.
type CreateTokenRequest struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
}

// TokenResponse serializes app token (without plaintext).
type TokenResponse struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Scopes    []string `json:"scopes"`
	CreatedAt string   `json:"created_at"`
	RevokedAt *string  `json:"revoked_at"`
}

// CreateTokenResponse returns token along plaintext.
type CreateTokenResponse struct {
	Token     TokenResponse `json:"token"`
	Plaintext string        `json:"plaintext"`
}

// FromToken maps domain to DTO.
func FromToken(t domain.AppToken) TokenResponse {
	resp := TokenResponse{
		ID:        t.ID,
		Name:      t.Name,
		Scopes:    t.Scopes,
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
	}
	if t.RevokedAt != nil {
		formatted := t.RevokedAt.Format(time.RFC3339)
		resp.RevokedAt = &formatted
	}
	return resp
}

// FromTokens maps slice.
func FromTokens(tokens []domain.AppToken) []TokenResponse {
	items := make([]TokenResponse, 0, len(tokens))
	for _, t := range tokens {
		items = append(items, FromToken(t))
	}
	return items
}
