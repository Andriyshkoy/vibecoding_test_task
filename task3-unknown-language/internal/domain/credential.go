package domain

import "time"

// Environment enumerates allowable credential environments.
type Environment string

const (
	// EnvironmentDev marks development environment credentials.
	EnvironmentDev Environment = "dev"
	// EnvironmentStaging marks staging environment credentials.
	EnvironmentStaging Environment = "staging"
	// EnvironmentProd marks production environment credentials.
	EnvironmentProd Environment = "prod"
)

// ValidEnvironments returns the whitelist of accepted environments.
func ValidEnvironments() []Environment {
	return []Environment{EnvironmentDev, EnvironmentStaging, EnvironmentProd}
}

// Credential aggregates metadata about a secret without exposing its value.
type Credential struct {
	ID           string
	ProviderID   string
	Env          Environment
	KeyName      string
	MaskHint     string
	ExpiresAt    *time.Time
	Tags         []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	RotatedAt    *time.Time
	IsRevoked    bool
	RotationHint string
	Version      int
	ExpiringSoon bool
}

// CredentialSecret wraps encrypted payloads.
type CredentialSecret struct {
	CredentialID string
	Ciphertext   []byte
	Version      int
	CreatedAt    time.Time
}

// RevealAudit tracks reveal operations for compliance.
type RevealAudit struct {
	ID           string
	CredentialID string
	Actor        string
	Reason       string
	CreatedAt    time.Time
}
