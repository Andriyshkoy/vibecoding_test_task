package domain

import "time"

// AppToken models machine access token metadata.
type AppToken struct {
	ID        string
	Name      string
	Scopes    []string
	Hash      string
	CreatedAt time.Time
	RevokedAt *time.Time
}
