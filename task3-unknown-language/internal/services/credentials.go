package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/observability"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services/crypto"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

const (
	scopeReveal = "read:credentials"
)

// CredentialService manages credential lifecycle.
type CredentialService struct {
	store    *repo.Store
	crypto   *crypto.Manager
	validate *validator.Validate
	clock    Clock
	metrics  *observability.Metrics
}

// NewCredentialService wires dependencies.
func NewCredentialService(store *repo.Store, crypto *crypto.Manager, validate *validator.Validate, clock Clock, metrics *observability.Metrics) *CredentialService {
	if clock == nil {
		clock = NewClock()
	}
	return &CredentialService{store: store, crypto: crypto, validate: validate, clock: clock, metrics: metrics}
}

// CreateCredentialInput describes creation payload.
type CreateCredentialInput struct {
	ProviderID   string     `validate:"required"`
	Env          string     `validate:"required,env"`
	KeyName      string     `validate:"required,credential_key"`
	Value        string     `validate:"required,min=8"`
	Tags         []string   `validate:"omitempty,dive,required"`
	ExpiresAt    *time.Time `validate:"omitempty"`
	RotationHint string     `validate:"max=256"`
}

// UpdateCredentialInput updates metadata.
type UpdateCredentialInput struct {
	CredentialID string     `validate:"required"`
	MaskHint     string     `validate:"max=256"`
	ExpiresAt    *time.Time `validate:"omitempty"`
	Tags         []string   `validate:"omitempty,dive,required"`
	RotationHint string     `validate:"max=256"`
}

// RotateCredentialInput rotates secret value.
type RotateCredentialInput struct {
	CredentialID string `validate:"required"`
	Value        string `validate:"required,min=8"`
	RotationHint string `validate:"max=256"`
}

// RevealCredentialResult returns decrypted secret.
type RevealCredentialResult struct {
	Credential domain.Credential
	Value      string
}

// ListCredentialsInput filters listing.
type ListCredentialsInput struct {
	ProviderID     string
	Env            string
	Tag            string
	ExpiringInDays *int32
	IncludeRevoked bool
	Limit          int32
	Offset         int32
}

// Create provisions credential and audit record.
func (s *CredentialService) Create(ctx context.Context, actor AccessContext, input CreateCredentialInput) (*domain.Credential, error) {
	if err := s.validate.Struct(input); err != nil {
		return nil, errs.Wrap(errs.CodeInvalid, "invalid credential payload", err)
	}
	if input.ExpiresAt != nil && !input.ExpiresAt.After(s.clock.Now()) {
		return nil, errs.New(errs.CodeInvalid, "expires_at must be in the future")
	}

	tags := NormalizeTags(input.Tags)
	ciphertext, err := s.crypto.Encrypt([]byte(input.Value))
	if err != nil {
		return nil, fmt.Errorf("encrypt credential: %w", err)
	}

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := observeDB(s.metrics, "provider_get", func() error {
		_, err := tx.GetProviderByID(ctx, input.ProviderID)
		return err
	}); err != nil {
		return nil, err
	}

	mask := maskValue(input.Value)
	cred, err := observeResult(s.metrics, "credential_create", func() (*domain.Credential, error) {
		return tx.CreateCredential(ctx, repo.CredentialCreate{
			ProviderID:     input.ProviderID,
			Env:            domain.Environment(input.Env),
			KeyName:        input.KeyName,
			ValueEncrypted: ciphertext,
			MaskHint:       mask,
			ExpiresAt:      input.ExpiresAt,
			Tags:           tags,
			RotationHint:   optionalString(input.RotationHint),
		})
	})
	if err != nil {
		return nil, err
	}

	if err := observeDB(s.metrics, "audit_create", func() error {
		return tx.CreateAuditLog(ctx, domain.AuditLog{
			Actor:      actor.Actor,
			Action:     "credential.create",
			TargetType: "credential",
			TargetID:   cred.ID,
			Metadata: map[string]any{
				"provider_id": cred.ProviderID,
				"env":         cred.Env,
				"key_name":    cred.KeyName,
			},
		})
	}); err != nil {
		return nil, fmt.Errorf("audit credential create: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return cred, nil
}

// Update adjusts metadata (no secret change).
func (s *CredentialService) Update(ctx context.Context, actor AccessContext, input UpdateCredentialInput) (*domain.Credential, error) {
	if err := s.validate.Struct(input); err != nil {
		return nil, errs.Wrap(errs.CodeInvalid, "invalid update payload", err)
	}
	if input.ExpiresAt != nil && !input.ExpiresAt.After(s.clock.Now()) {
		return nil, errs.New(errs.CodeInvalid, "expires_at must be in the future")
	}
	tags := NormalizeTags(input.Tags)

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := observeDB(s.metrics, "credential_update_metadata", func() error {
		return tx.UpdateCredentialMetadata(ctx, repo.CredentialUpdate{
			ID:           input.CredentialID,
			MaskHint:     input.MaskHint,
			ExpiresAt:    input.ExpiresAt,
			Tags:         tags,
			RotationHint: optionalString(input.RotationHint),
		})
	}); err != nil {
		return nil, err
	}

	cred, err := observeResult(s.metrics, "credential_get", func() (*domain.Credential, error) {
		return tx.GetCredential(ctx, input.CredentialID)
	})
	if err != nil {
		return nil, err
	}

	if err := observeDB(s.metrics, "audit_create", func() error {
		return tx.CreateAuditLog(ctx, domain.AuditLog{
			Actor:      actor.Actor,
			Action:     "credential.update",
			TargetType: "credential",
			TargetID:   cred.ID,
			Metadata: map[string]any{
				"mask_hint":     cred.MaskHint,
				"expires_at":    cred.ExpiresAt,
				"tags":          cred.Tags,
				"rotation_hint": cred.RotationHint,
			},
		})
	}); err != nil {
		return nil, fmt.Errorf("audit credential update: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return cred, nil
}

// Rotate updates credential secret and resets revoke flag.
func (s *CredentialService) Rotate(ctx context.Context, actor AccessContext, input RotateCredentialInput) (*domain.Credential, error) {
	if err := s.validate.Struct(input); err != nil {
		return nil, errs.Wrap(errs.CodeInvalid, "invalid rotate payload", err)
	}

	ciphertext, err := s.crypto.Encrypt([]byte(input.Value))
	if err != nil {
		return nil, fmt.Errorf("encrypt credential: %w", err)
	}

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := observeDB(s.metrics, "credential_rotate", func() error {
		return tx.UpdateCredentialSecret(ctx, repo.CredentialSecretUpdate{
			ID:             input.CredentialID,
			ValueEncrypted: ciphertext,
			MaskHint:       maskValue(input.Value),
			RotationHint:   optionalString(input.RotationHint),
		})
	}); err != nil {
		return nil, err
	}

	cred, err := observeResult(s.metrics, "credential_get", func() (*domain.Credential, error) {
		return tx.GetCredential(ctx, input.CredentialID)
	})
	if err != nil {
		return nil, err
	}

	if err := observeDB(s.metrics, "audit_create", func() error {
		return tx.CreateAuditLog(ctx, domain.AuditLog{
			Actor:      actor.Actor,
			Action:     "credential.rotate",
			TargetType: "credential",
			TargetID:   cred.ID,
			Metadata: map[string]any{
				"version": cred.Version,
			},
		})
	}); err != nil {
		return nil, fmt.Errorf("audit credential rotate: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return cred, nil
}

// Revoke marks credential revoked and logs audit.
func (s *CredentialService) Revoke(ctx context.Context, actor AccessContext, credentialID string) (*domain.Credential, error) {
	if credentialID == "" {
		return nil, errs.New(errs.CodeInvalid, "credential id required")
	}

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if err := observeDB(s.metrics, "credential_revoke", func() error {
		return tx.MarkCredentialRevoked(ctx, credentialID)
	}); err != nil {
		return nil, err
	}

	cred, err := observeResult(s.metrics, "credential_get", func() (*domain.Credential, error) {
		return tx.GetCredential(ctx, credentialID)
	})
	if err != nil {
		return nil, err
	}

	if err := observeDB(s.metrics, "audit_create", func() error {
		return tx.CreateAuditLog(ctx, domain.AuditLog{
			Actor:      actor.Actor,
			Action:     "credential.revoke",
			TargetType: "credential",
			TargetID:   cred.ID,
			Metadata:   map[string]any{"revoked": true},
		})
	}); err != nil {
		return nil, fmt.Errorf("audit credential revoke: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return cred, nil
}

// Reveal decrypts secret for authorized actors and emits audit trail.
func (s *CredentialService) Reveal(ctx context.Context, actor AccessContext, credentialID, reason string) (*RevealCredentialResult, error) {
	if credentialID == "" {
		return nil, errs.New(errs.CodeInvalid, "credential id required")
	}
	if !(actor.IsPrivileged() || actor.HasScope(scopeReveal)) {
		if s.metrics != nil {
			s.metrics.IncReveal(false)
		}
		return nil, errs.New(errs.CodeForbidden, "insufficient permissions to reveal secret")
	}

	tx, err := s.store.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	cred, err := observeResult(s.metrics, "credential_get", func() (*domain.Credential, error) {
		return tx.GetCredential(ctx, credentialID)
	})
	if err != nil {
		return nil, err
	}
	if cred.IsRevoked {
		return nil, errs.New(errs.CodeForbidden, "credential revoked")
	}

	var secretBytes []byte
	if err := observeDB(s.metrics, "credential_secret", func() error {
		val, _, err := tx.GetCredentialSecret(ctx, credentialID)
		if err != nil {
			return err
		}
		secretBytes = val
		return nil
	}); err != nil {
		return nil, err
	}

	plain, err := s.crypto.Decrypt(secretBytes)
	if err != nil {
		return nil, fmt.Errorf("decrypt credential: %w", err)
	}

	if err := observeDB(s.metrics, "reveal_audit", func() error {
		return tx.CreateRevealAudit(ctx, credentialID, actor.Actor, reason)
	}); err != nil {
		return nil, fmt.Errorf("reveal audit: %w", err)
	}

	if err := observeDB(s.metrics, "audit_create", func() error {
		return tx.CreateAuditLog(ctx, domain.AuditLog{
			Actor:      actor.Actor,
			Action:     "credential.reveal",
			TargetType: "credential",
			TargetID:   cred.ID,
			Metadata:   map[string]any{"reason": reason},
		})
	}); err != nil {
		return nil, fmt.Errorf("audit credential reveal: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	if s.metrics != nil {
		s.metrics.IncReveal(true)
	}

	return &RevealCredentialResult{Credential: *cred, Value: string(plain)}, nil
}

// List returns filtered credentials.
func (s *CredentialService) List(ctx context.Context, input ListCredentialsInput) ([]domain.Credential, error) {
	if input.Limit == 0 {
		input.Limit = 50
	}
	var exp *int32
	if input.ExpiringInDays != nil {
		if *input.ExpiringInDays <= 0 {
			return nil, errs.New(errs.CodeInvalid, "expiring_in_days must be positive")
		}
		exp = input.ExpiringInDays
	}

	creds, err := s.store.ListCredentials(ctx, repo.CredentialFilter{
		ProviderID:     input.ProviderID,
		Env:            domain.Environment(input.Env),
		Tag:            strings.ToLower(strings.TrimSpace(input.Tag)),
		ExpiringInDays: exp,
		IncludeRevoked: input.IncludeRevoked,
		Limit:          input.Limit,
		Offset:         input.Offset,
	})
	if err != nil {
		return nil, err
	}

	if s.metrics != nil {
		now := s.clock.Now()
		s.metrics.SetExpiring("7", float64(countExpiring(creds, now, 7)))
		s.metrics.SetExpiring("14", float64(countExpiring(creds, now, 14)))
		s.metrics.SetExpiring("30", float64(countExpiring(creds, now, 30)))
	}

	return creds, nil
}

// Get returns credential metadata by id.
func (s *CredentialService) Get(ctx context.Context, id string) (*domain.Credential, error) {
	if id == "" {
		return nil, errs.New(errs.CodeInvalid, "credential id required")
	}
	cred, err := s.store.GetCredential(ctx, id)
	if err != nil {
		return nil, err
	}
	return cred, nil
}

func maskValue(value string) string {
	runes := []rune(value)
	n := len(runes)
	if n == 0 {
		return ""
	}
	if n <= 4 {
		return strings.Repeat("*", n)
	}
	prefixLen := 2
	suffixLen := 2
	if n > 8 {
		prefixLen = 4
		suffixLen = 4
	} else if n < prefixLen+suffixLen {
		suffixLen = n - prefixLen
		if suffixLen < 0 {
			suffixLen = 0
		}
	}
	prefix := string(runes[:prefixLen])
	suffix := ""
	if suffixLen > 0 {
		suffix = string(runes[n-suffixLen:])
	}
	masked := strings.Repeat("*", max(0, n-prefixLen-suffixLen))
	return prefix + masked + suffix
}

func optionalString(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func observeDB(m *observability.Metrics, op string, fn func() error) error {
	start := time.Now()
	err := fn()
	if m != nil {
		m.ObserveDB(op, time.Since(start))
	}
	return err
}

func observeResult[T any](m *observability.Metrics, op string, fn func() (T, error)) (T, error) {
	start := time.Now()
	res, err := fn()
	if m != nil {
		m.ObserveDB(op, time.Since(start))
	}
	return res, err
}

func countExpiring(creds []domain.Credential, now time.Time, window int) int {
	if window <= 0 {
		return 0
	}
	deadline := now.Add(time.Duration(window) * 24 * time.Hour)
	count := 0
	for _, cred := range creds {
		if cred.ExpiresAt == nil {
			continue
		}
		if cred.ExpiresAt.After(deadline) || !cred.ExpiresAt.After(now) {
			continue
		}
		count++
	}
	return count
}
