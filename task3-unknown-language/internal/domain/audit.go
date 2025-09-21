// Package domain contains core entities independent of transports and storage.
package domain

import "time"

// AuditLog represents an audit trail record.
type AuditLog struct {
	ID         string
	Actor      string
	Action     string
	TargetType string
	TargetID   string
	Metadata   map[string]any
	CreatedAt  time.Time
}
