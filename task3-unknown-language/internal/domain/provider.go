package domain

import "time"

// Provider describes an external system that issues credentials.
type Provider struct {
	ID          string
	Name        string
	Description string
	CreatedAt   time.Time
}
