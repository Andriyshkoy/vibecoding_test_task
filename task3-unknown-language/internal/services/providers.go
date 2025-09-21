package services

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// ProviderService coordinates provider use-cases.
type ProviderService struct {
	store    *repo.Store
	validate *validator.Validate
}

// NewProviderService constructs ProviderService.
func NewProviderService(store *repo.Store, validate *validator.Validate) *ProviderService {
	return &ProviderService{store: store, validate: validate}
}

// CreateProviderInput describes creation payload.
type CreateProviderInput struct {
	Name        string `validate:"required,provider_name"`
	Description string `validate:"max=512"`
}

// ListProvidersInput configures listing.
type ListProvidersInput struct {
	Search string
	Limit  int32
	Offset int32
}

// Create registers a new provider and writes audit trail.
func (s *ProviderService) Create(ctx context.Context, actor AccessContext, input CreateProviderInput) (*domain.Provider, error) {
	if err := s.validate.Struct(input); err != nil {
		return nil, errs.Wrap(errs.CodeInvalid, "invalid provider payload", err)
	}

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	provider, err := tx.CreateProvider(ctx, domain.Provider{
		Name:        input.Name,
		Description: input.Description,
	})
	if err != nil {
		return nil, err
	}

	auditErr := tx.CreateAuditLog(ctx, domain.AuditLog{
		Actor:      actor.Actor,
		Action:     "provider.create",
		TargetType: "provider",
		TargetID:   provider.ID,
		Metadata: map[string]any{
			"name": provider.Name,
		},
	})
	if auditErr != nil {
		return nil, fmt.Errorf("audit provider create: %w", auditErr)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return provider, nil
}

// Get returns provider by ID.
func (s *ProviderService) Get(ctx context.Context, id string) (*domain.Provider, error) {
	if id == "" {
		return nil, errs.New(errs.CodeInvalid, "provider id is required")
	}
	return s.store.GetProviderByID(ctx, id)
}

// List returns paginated provider list.
func (s *ProviderService) List(ctx context.Context, input ListProvidersInput) ([]domain.Provider, error) {
	if input.Limit == 0 {
		input.Limit = 50
	}
	return s.store.ListProviders(ctx, repo.ProviderFilter{
		Search: input.Search,
		Limit:  input.Limit,
		Offset: input.Offset,
	})
}
