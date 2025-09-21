// Package services contains business use case orchestration.
package services

import (
	"context"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
)

// AuditService exposes audit queries.
type AuditService struct {
	store *repo.Store
}

// NewAuditService creates service.
func NewAuditService(store *repo.Store) *AuditService {
	return &AuditService{store: store}
}

// List returns audit log entries.
func (s *AuditService) List(ctx context.Context, filter repo.AuditFilter) ([]domain.AuditLog, error) {
	if filter.Limit == 0 {
		filter.Limit = 50
	}
	return s.store.ListAuditLogs(ctx, filter)
}
