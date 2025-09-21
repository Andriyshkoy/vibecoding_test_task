// Package dto contains HTTP transport data transfer objects.
package dto

import (
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
)

// CreateProviderRequest describes payload for provider creation.
type CreateProviderRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ProviderResponse serializes provider entity.
type ProviderResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
}

// ProviderListResponse wraps multiple providers.
type ProviderListResponse struct {
	Items []ProviderResponse `json:"items"`
}

// FromProvider maps domain to DTO.
func FromProvider(p domain.Provider) ProviderResponse {
	return ProviderResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
	}
}
