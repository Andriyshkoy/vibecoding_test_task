package dto

import (
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
)

// CreateCredentialRequest payload for credential create.
type CreateCredentialRequest struct {
	ProviderID   string     `json:"provider_id"`
	Env          string     `json:"env"`
	KeyName      string     `json:"key_name"`
	Value        string     `json:"value"`
	Tags         []string   `json:"tags"`
	ExpiresAt    *time.Time `json:"expires_at"`
	RotationHint string     `json:"rotation_hint"`
}

// UpdateCredentialRequest updates metadata.
type UpdateCredentialRequest struct {
	MaskHint     string     `json:"mask_hint"`
	ExpiresAt    *time.Time `json:"expires_at"`
	Tags         []string   `json:"tags"`
	RotationHint string     `json:"rotation_hint"`
}

// RotateCredentialRequest rotates secret value.
type RotateCredentialRequest struct {
	Value        string `json:"value"`
	RotationHint string `json:"rotation_hint"`
}

// RevealCredentialRequest carries additional metadata for reveal operations.
type RevealCredentialRequest struct {
	Reason string `json:"reason"`
}

// CredentialResponse serializes credential metadata.
type CredentialResponse struct {
	ID           string   `json:"id"`
	ProviderID   string   `json:"provider_id"`
	Env          string   `json:"env"`
	KeyName      string   `json:"key_name"`
	MaskHint     string   `json:"mask_hint"`
	ExpiresAt    *string  `json:"expires_at"`
	Tags         []string `json:"tags"`
	CreatedAt    string   `json:"created_at"`
	UpdatedAt    string   `json:"updated_at"`
	RotatedAt    *string  `json:"rotated_at"`
	IsRevoked    bool     `json:"is_revoked"`
	RotationHint string   `json:"rotation_hint"`
	Version      int      `json:"version"`
	ExpiringSoon bool     `json:"expiring_soon"`
}

// RevealCredentialResponse returns decrypted value.
type RevealCredentialResponse struct {
	Credential CredentialResponse `json:"credential"`
	Value      string             `json:"value"`
}

// FromCredential maps domain to DTO.
func FromCredential(c domain.Credential) CredentialResponse {
	resp := CredentialResponse{
		ID:           c.ID,
		ProviderID:   c.ProviderID,
		Env:          string(c.Env),
		KeyName:      c.KeyName,
		MaskHint:     c.MaskHint,
		Tags:         c.Tags,
		CreatedAt:    c.CreatedAt.Format(time.RFC3339),
		UpdatedAt:    c.UpdatedAt.Format(time.RFC3339),
		IsRevoked:    c.IsRevoked,
		RotationHint: c.RotationHint,
		Version:      c.Version,
		ExpiringSoon: c.ExpiringSoon,
	}
	if c.ExpiresAt != nil {
		formatted := c.ExpiresAt.Format(time.RFC3339)
		resp.ExpiresAt = &formatted
	}
	if c.RotatedAt != nil {
		formatted := c.RotatedAt.Format(time.RFC3339)
		resp.RotatedAt = &formatted
	}
	return resp
}

// FromCredentials maps slice to DTO.
func FromCredentials(creds []domain.Credential) []CredentialResponse {
	items := make([]CredentialResponse, 0, len(creds))
	for _, c := range creds {
		items = append(items, FromCredential(c))
	}
	return items
}
