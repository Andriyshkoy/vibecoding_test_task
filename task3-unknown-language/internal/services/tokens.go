package services

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// TokenService handles machine app tokens.
type TokenService struct {
	store    *repo.Store
	validate *validator.Validate
}

// NewTokenService creates service.
func NewTokenService(store *repo.Store, validate *validator.Validate) *TokenService {
	return &TokenService{store: store, validate: validate}
}

// CreateTokenInput describes issue payload.
type CreateTokenInput struct {
	Name   string   `validate:"required,provider_name"`
	Scopes []string `validate:"required,min=1,dive,required"`
}

// CreateTokenResult returns hashed entity and plaintext secret.
type CreateTokenResult struct {
	Token     domain.AppToken
	Plaintext string
}

// Create issues token, storing hash and returning plaintext once.
func (s *TokenService) Create(ctx context.Context, actor AccessContext, input CreateTokenInput) (*CreateTokenResult, error) {
	if err := s.validate.Struct(input); err != nil {
		return nil, errs.Wrap(errs.CodeInvalid, "invalid token payload", err)
	}

	plain, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	cleanScopes := normalizeScopes(input.Scopes)
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash token: %w", err)
	}

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	token, err := tx.CreateAppToken(ctx, domain.AppToken{
		Name:   input.Name,
		Scopes: cleanScopes,
		Hash:   string(hash),
	})
	if err != nil {
		return nil, err
	}

	auditErr := tx.CreateAuditLog(ctx, domain.AuditLog{
		Actor:      actor.Actor,
		Action:     "token.issue",
		TargetType: "app_token",
		TargetID:   token.ID,
		Metadata: map[string]any{
			"scopes": token.Scopes,
		},
	})
	if auditErr != nil {
		return nil, fmt.Errorf("audit token issue: %w", auditErr)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &CreateTokenResult{Token: *token, Plaintext: plain}, nil
}

// List tokens with filters.
func (s *TokenService) List(ctx context.Context, filter repo.AppTokenFilter) ([]domain.AppToken, error) {
	if filter.Limit == 0 {
		filter.Limit = 50
	}
	return s.store.ListAppTokens(ctx, filter)
}

// Revoke token by ID.
func (s *TokenService) Revoke(ctx context.Context, actor AccessContext, id string) (*domain.AppToken, error) {
	if id == "" {
		return nil, errs.New(errs.CodeInvalid, "token id required")
	}
	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := tx.RevokeAppToken(ctx, id); err != nil {
		return nil, err
	}
	token, err := tx.GetAppTokenByID(ctx, id)
	if err != nil {
		return nil, err
	}
	auditErr := tx.CreateAuditLog(ctx, domain.AuditLog{
		Actor:      actor.Actor,
		Action:     "token.revoke",
		TargetType: "app_token",
		TargetID:   id,
	})
	if auditErr != nil {
		return nil, fmt.Errorf("audit token revoke: %w", auditErr)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return token, nil
}

// Verify checks plaintext token against stored hash.
func (s *TokenService) Verify(ctx context.Context, id, plaintext string) (*domain.AppToken, error) {
	if id == "" || plaintext == "" {
		return nil, errs.New(errs.CodeInvalid, "id and token required")
	}
	token, err := s.store.GetAppTokenByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if token.RevokedAt != nil {
		return nil, errs.New(errs.CodeForbidden, "token revoked")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(token.Hash), []byte(plaintext)); err != nil {
		return nil, errs.New(errs.CodeUnauthorized, "invalid token")
	}
	return token, nil
}

func randomToken(bytesLength int) (string, error) {
	buf := make([]byte, bytesLength)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("rand: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func normalizeScopes(scopes []string) []string {
	result := make([]string, 0, len(scopes))
	seen := map[string]struct{}{}
	for _, scope := range scopes {
		s := strings.TrimSpace(scope)
		if s == "" {
			continue
		}
		s = strings.ToLower(s)
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		result = append(result, s)
	}
	return result
}

// Bootstrap ensures predefined token exists with provided plaintext secret.
func (s *TokenService) Bootstrap(ctx context.Context, name, plaintext string, scopes []string) error {
	if name == "" || plaintext == "" {
		return nil
	}
	_, err := s.store.GetAppTokenByName(ctx, name)
	if err == nil {
		return nil
	}
	if !errs.Is(err, errs.CodeNotFound) {
		return err
	}
	cleanScopes := normalizeScopes(scopes)
	hash, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash token: %w", err)
	}
	_, err = s.store.CreateAppToken(ctx, domain.AppToken{
		Name:   name,
		Scopes: cleanScopes,
		Hash:   string(hash),
	})
	return err
}
