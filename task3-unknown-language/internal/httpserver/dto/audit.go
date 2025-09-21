package dto

import (
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
)

// AuditResponse serializes audit log entry.
type AuditResponse struct {
	ID         string         `json:"id"`
	Actor      string         `json:"actor"`
	Action     string         `json:"action"`
	TargetType string         `json:"target_type"`
	TargetID   string         `json:"target_id"`
	Metadata   map[string]any `json:"metadata"`
	CreatedAt  string         `json:"created_at"`
}

// FromAudits maps domain slice.
func FromAudits(entries []domain.AuditLog) []AuditResponse {
	result := make([]AuditResponse, 0, len(entries))
	for _, entry := range entries {
		result = append(result, AuditResponse{
			ID:         entry.ID,
			Actor:      entry.Actor,
			Action:     entry.Action,
			TargetType: entry.TargetType,
			TargetID:   entry.TargetID,
			Metadata:   entry.Metadata,
			CreatedAt:  entry.CreatedAt.Format(time.RFC3339),
		})
	}
	return result
}
