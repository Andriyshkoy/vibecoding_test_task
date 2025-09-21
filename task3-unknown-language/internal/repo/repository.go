// Package repo provides database persistence adapters built on sqlc queries.
package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/repo/sqlc"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// Store encapsulates database access through generated queries.
type Store struct {
	db      *sql.DB
	queries *sqlc.Queries
}

// New instantiates repository store.
func New(db *sql.DB) *Store {
	return &Store{db: db, queries: sqlc.New(db)}
}

// Tx represents a database transaction with typed queries.
type Tx struct {
	tx      *sql.Tx
	queries *sqlc.Queries
}

// BeginTx starts a transaction.
func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (*Tx, error) {
	tx, err := s.db.BeginTx(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	return &Tx{tx: tx, queries: s.queries.WithTx(tx)}, nil
}

// Commit finalizes transaction.
func (t *Tx) Commit() error {
	return t.tx.Commit()
}

// Rollback aborts transaction.
func (t *Tx) Rollback() error {
	return t.tx.Rollback()
}

// Provider operations -------------------------------------------------------

// CreateProvider inserts new provider and returns hydrated entity.
func (s *Store) CreateProvider(ctx context.Context, provider domain.Provider) (*domain.Provider, error) {
	return createProvider(ctx, s.queries, provider)
}

// CreateProvider inserts provider within transaction.
func (t *Tx) CreateProvider(ctx context.Context, provider domain.Provider) (*domain.Provider, error) {
	return createProvider(ctx, t.queries, provider)
}

func createProvider(ctx context.Context, q *sqlc.Queries, provider domain.Provider) (*domain.Provider, error) {
	if provider.ID == "" {
		provider.ID = uuid.NewString()
	}
	var desc *string
	if strings.TrimSpace(provider.Description) != "" {
		desc = &provider.Description
	}
	if err := q.CreateProvider(ctx, sqlc.CreateProviderParams{
		ID:          provider.ID,
		Name:        provider.Name,
		Description: desc,
	}); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errs.New(errs.CodeConflict, "provider name already exists")
		}
		return nil, fmt.Errorf("create provider: %w", err)
	}
	return getProviderByID(ctx, q, provider.ID)
}

// GetProviderByID fetches provider by identifier.
func (s *Store) GetProviderByID(ctx context.Context, id string) (*domain.Provider, error) {
	return getProviderByID(ctx, s.queries, id)
}

// GetProviderByID fetches inside transaction.
func (t *Tx) GetProviderByID(ctx context.Context, id string) (*domain.Provider, error) {
	return getProviderByID(ctx, t.queries, id)
}

func getProviderByID(ctx context.Context, q *sqlc.Queries, id string) (*domain.Provider, error) {
	row, err := q.GetProviderByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.New(errs.CodeNotFound, "provider not found")
		}
		return nil, fmt.Errorf("get provider: %w", err)
	}
	return &domain.Provider{
		ID:          row.ID,
		Name:        row.Name,
		Description: derefString(row.Description),
		CreatedAt:   row.CreatedAt,
	}, nil
}

// GetProviderByName fetches provider using normalized name.
func (s *Store) GetProviderByName(ctx context.Context, name string) (*domain.Provider, error) {
	return getProviderByName(ctx, s.queries, name)
}

// GetProviderByName fetches provider inside a transaction.
func (t *Tx) GetProviderByName(ctx context.Context, name string) (*domain.Provider, error) {
	return getProviderByName(ctx, t.queries, name)
}

func getProviderByName(ctx context.Context, q *sqlc.Queries, name string) (*domain.Provider, error) {
	row, err := q.GetProviderByName(ctx, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.New(errs.CodeNotFound, "provider not found")
		}
		return nil, fmt.Errorf("get provider by name: %w", err)
	}
	return &domain.Provider{
		ID:          row.ID,
		Name:        row.Name,
		Description: derefString(row.Description),
		CreatedAt:   row.CreatedAt,
	}, nil
}

// ProviderFilter controls list behaviour.
type ProviderFilter struct {
	Search string
	Limit  int32
	Offset int32
}

// ListProviders lists providers using filter.
func (s *Store) ListProviders(ctx context.Context, filter ProviderFilter) ([]domain.Provider, error) {
	return listProviders(ctx, s.queries, filter)
}

// ListProviders lists providers inside the transaction scope.
func (t *Tx) ListProviders(ctx context.Context, filter ProviderFilter) ([]domain.Provider, error) {
	return listProviders(ctx, t.queries, filter)
}

func listProviders(ctx context.Context, q *sqlc.Queries, filter ProviderFilter) ([]domain.Provider, error) {
	var search interface{}
	if trimmed := strings.TrimSpace(filter.Search); trimmed != "" {
		search = trimmed
	}
	rows, err := q.ListProviders(ctx, sqlc.ListProvidersParams{
		Search: search,
		Offset: int64(filter.Offset),
		Limit:  int64(filter.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list providers: %w", err)
	}
	providers := make([]domain.Provider, 0, len(rows))
	for _, row := range rows {
		providers = append(providers, domain.Provider{
			ID:          row.ID,
			Name:        row.Name,
			Description: derefString(row.Description),
			CreatedAt:   row.CreatedAt,
		})
	}
	return providers, nil
}

// Credential operations -----------------------------------------------------

// CredentialCreate contains data for new credential.
type CredentialCreate struct {
	ID             string
	ProviderID     string
	Env            domain.Environment
	KeyName        string
	ValueEncrypted []byte
	MaskHint       string
	ExpiresAt      *time.Time
	Tags           []string
	RotationHint   *string
}

// CredentialUpdate metadata change.
type CredentialUpdate struct {
	ID           string
	MaskHint     string
	ExpiresAt    *time.Time
	Tags         []string
	RotationHint *string
}

// CredentialSecretUpdate updates encrypted payload (rotation).
type CredentialSecretUpdate struct {
	ID             string
	ValueEncrypted []byte
	MaskHint       string
	RotationHint   *string
}

// CredentialFilter controls list query.
type CredentialFilter struct {
	ProviderID     string
	Env            domain.Environment
	Tag            string
	ExpiringInDays *int32
	IncludeRevoked bool
	Limit          int32
	Offset         int32
}

// CreateCredential inserts a credential outside of an explicit transaction.
func (s *Store) CreateCredential(ctx context.Context, create CredentialCreate) (*domain.Credential, error) {
	return createCredential(ctx, s.queries, create)
}

// CreateCredential inserts a credential within a transaction.
func (t *Tx) CreateCredential(ctx context.Context, create CredentialCreate) (*domain.Credential, error) {
	return createCredential(ctx, t.queries, create)
}

func createCredential(ctx context.Context, q *sqlc.Queries, create CredentialCreate) (*domain.Credential, error) {
	if create.ID == "" {
		create.ID = uuid.NewString()
	}
	tagsJSON, err := encodeTags(create.Tags)
	if err != nil {
		return nil, err
	}
	if err := q.CreateCredential(ctx, sqlc.CreateCredentialParams{
		ID:             create.ID,
		ProviderID:     create.ProviderID,
		Env:            string(create.Env),
		KeyName:        create.KeyName,
		ValueEncrypted: create.ValueEncrypted,
		MaskHint:       create.MaskHint,
		ExpiresAt:      create.ExpiresAt,
		Tags:           tagsJSON,
		RotationHint:   create.RotationHint,
		Version:        1,
	}); err != nil {
		return nil, fmt.Errorf("create credential: %w", err)
	}
	if err := q.InsertCredentialVersion(ctx, sqlc.InsertCredentialVersionParams{
		ID:             uuid.NewString(),
		CredentialID:   create.ID,
		ValueEncrypted: create.ValueEncrypted,
		Version:        1,
	}); err != nil {
		return nil, fmt.Errorf("create credential version: %w", err)
	}
	cred, err := getCredential(ctx, q, create.ID)
	if err != nil {
		return nil, err
	}
	return cred, nil
}

// UpdateCredentialMetadata updates credential metadata without secret rotation.
func (s *Store) UpdateCredentialMetadata(ctx context.Context, update CredentialUpdate) error {
	return updateCredentialMetadata(ctx, s.queries, update)
}

// UpdateCredentialMetadata updates credential metadata within a transaction.
func (t *Tx) UpdateCredentialMetadata(ctx context.Context, update CredentialUpdate) error {
	return updateCredentialMetadata(ctx, t.queries, update)
}

func updateCredentialMetadata(ctx context.Context, q *sqlc.Queries, update CredentialUpdate) error {
	tagsJSON, err := encodeTags(update.Tags)
	if err != nil {
		return err
	}
	return q.UpdateCredentialMetadata(ctx, sqlc.UpdateCredentialMetadataParams{
		MaskHint:     update.MaskHint,
		ExpiresAt:    update.ExpiresAt,
		Tags:         tagsJSON,
		RotationHint: update.RotationHint,
		ID:           update.ID,
	})
}

// UpdateCredentialSecret rotates encrypted credential value outside a manual transaction.
func (s *Store) UpdateCredentialSecret(ctx context.Context, update CredentialSecretUpdate) error {
	return updateCredentialSecret(ctx, s.queries, update)
}

// UpdateCredentialSecret rotates encrypted credential value within a transaction.
func (t *Tx) UpdateCredentialSecret(ctx context.Context, update CredentialSecretUpdate) error {
	return updateCredentialSecret(ctx, t.queries, update)
}

func updateCredentialSecret(ctx context.Context, q *sqlc.Queries, update CredentialSecretUpdate) error {
	if err := q.UpdateCredentialSecret(ctx, sqlc.UpdateCredentialSecretParams{
		ValueEncrypted: update.ValueEncrypted,
		MaskHint:       update.MaskHint,
		RotationHint:   update.RotationHint,
		ID:             update.ID,
	}); err != nil {
		return err
	}
	secret, err := q.GetCredentialSecret(ctx, update.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errs.New(errs.CodeNotFound, "credential not found")
		}
		return fmt.Errorf("fetch credential version: %w", err)
	}
	return q.InsertCredentialVersion(ctx, sqlc.InsertCredentialVersionParams{
		ID:             uuid.NewString(),
		CredentialID:   update.ID,
		ValueEncrypted: update.ValueEncrypted,
		Version:        secret.Version,
	})
}

// MarkCredentialRevoked flags credential as revoked outside a transaction.
func (s *Store) MarkCredentialRevoked(ctx context.Context, id string) error {
	return s.queries.MarkCredentialRevoked(ctx, id)
}

// MarkCredentialRevoked flags credential as revoked within a transaction.
func (t *Tx) MarkCredentialRevoked(ctx context.Context, id string) error {
	return t.queries.MarkCredentialRevoked(ctx, id)
}

// GetCredential fetches credential metadata.
func (s *Store) GetCredential(ctx context.Context, id string) (*domain.Credential, error) {
	return getCredential(ctx, s.queries, id)
}

// GetCredential fetches credential metadata within a transaction.
func (t *Tx) GetCredential(ctx context.Context, id string) (*domain.Credential, error) {
	return getCredential(ctx, t.queries, id)
}

func getCredential(ctx context.Context, q *sqlc.Queries, id string) (*domain.Credential, error) {
	row, err := q.GetCredentialByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.New(errs.CodeNotFound, "credential not found")
		}
		return nil, fmt.Errorf("get credential: %w", err)
	}
	tags, err := parseTags(row.Tags)
	if err != nil {
		return nil, err
	}
	return &domain.Credential{
		ID:           row.ID,
		ProviderID:   row.ProviderID,
		Env:          domain.Environment(row.Env),
		KeyName:      row.KeyName,
		MaskHint:     row.MaskHint,
		ExpiresAt:    row.ExpiresAt,
		Tags:         tags,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
		RotatedAt:    row.RotatedAt,
		IsRevoked:    row.IsRevoked == 1,
		RotationHint: derefString(row.RotationHint),
		Version:      int(row.Version),
	}, nil
}

// GetCredentialSecret returns encrypted secret and version.
func (s *Store) GetCredentialSecret(ctx context.Context, id string) ([]byte, int64, error) {
	return getCredentialSecret(ctx, s.queries, id)
}

// GetCredentialSecret returns encrypted secret and version inside a transaction.
func (t *Tx) GetCredentialSecret(ctx context.Context, id string) ([]byte, int64, error) {
	return getCredentialSecret(ctx, t.queries, id)
}

func getCredentialSecret(ctx context.Context, q *sqlc.Queries, id string) ([]byte, int64, error) {
	row, err := q.GetCredentialSecret(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, errs.New(errs.CodeNotFound, "credential not found")
		}
		return nil, 0, fmt.Errorf("get credential secret: %w", err)
	}
	return row.ValueEncrypted, row.Version, nil
}

// ListCredentials returns credentials that match provided filter.
func (s *Store) ListCredentials(ctx context.Context, filter CredentialFilter) ([]domain.Credential, error) {
	return listCredentials(ctx, s.queries, filter)
}

// ListCredentials returns credentials within transaction scope.
func (t *Tx) ListCredentials(ctx context.Context, filter CredentialFilter) ([]domain.Credential, error) {
	return listCredentials(ctx, t.queries, filter)
}

func listCredentials(ctx context.Context, q *sqlc.Queries, filter CredentialFilter) ([]domain.Credential, error) {
	var provider interface{}
	if filter.ProviderID != "" {
		provider = filter.ProviderID
	}
	var env interface{}
	if filter.Env != "" {
		env = string(filter.Env)
	}
	var tag interface{}
	if filter.Tag != "" {
		tag = filter.Tag
	}
	var exp interface{}
	if filter.ExpiringInDays != nil {
		exp = *filter.ExpiringInDays
	}
	include := 0
	if filter.IncludeRevoked {
		include = 1
	}

	rows, err := q.ListCredentials(ctx, sqlc.ListCredentialsParams{
		ProviderID:     provider,
		Env:            env,
		Tag:            tag,
		ExpiringInDays: exp,
		IncludeRevoked: include,
		Offset:         int64(filter.Offset),
		Limit:          int64(filter.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list credentials: %w", err)
	}

	result := make([]domain.Credential, 0, len(rows))
	for _, row := range rows {
		tags, err := parseTags(row.Tags)
		if err != nil {
			return nil, err
		}
		result = append(result, domain.Credential{
			ID:           row.ID,
			ProviderID:   row.ProviderID,
			Env:          domain.Environment(row.Env),
			KeyName:      row.KeyName,
			MaskHint:     row.MaskHint,
			ExpiresAt:    row.ExpiresAt,
			Tags:         tags,
			CreatedAt:    row.CreatedAt,
			UpdatedAt:    row.UpdatedAt,
			RotatedAt:    row.RotatedAt,
			IsRevoked:    row.IsRevoked == 1,
			RotationHint: derefString(row.RotationHint),
			Version:      int(row.Version),
			ExpiringSoon: row.ExpiringSoon == 1,
		})
	}
	return result, nil
}

// Audit operations ----------------------------------------------------------

// AuditFilter limits audit log queries.
type AuditFilter struct {
	Actor      string
	Action     string
	TargetType string
	TargetID   string
	From       *time.Time
	To         *time.Time
	Limit      int32
	Offset     int32
}

// CreateAuditLog stores audit entry outside a transaction.
func (s *Store) CreateAuditLog(ctx context.Context, log domain.AuditLog) error {
	return createAuditLog(ctx, s.queries, log)
}

// CreateAuditLog stores audit entry within a transaction.
func (t *Tx) CreateAuditLog(ctx context.Context, log domain.AuditLog) error {
	return createAuditLog(ctx, t.queries, log)
}

func createAuditLog(ctx context.Context, q *sqlc.Queries, log domain.AuditLog) error {
	if log.ID == "" {
		log.ID = uuid.NewString()
	}
	payload, err := json.Marshal(log.Metadata)
	if err != nil {
		return fmt.Errorf("marshal metadata: %w", err)
	}
	return q.CreateAuditLog(ctx, sqlc.CreateAuditLogParams{
		ID:         log.ID,
		Actor:      log.Actor,
		Action:     log.Action,
		TargetType: log.TargetType,
		TargetID:   log.TargetID,
		Metadata:   string(payload),
	})
}

// ListAuditLogs returns audit entries with filters.
func (s *Store) ListAuditLogs(ctx context.Context, filter AuditFilter) ([]domain.AuditLog, error) {
	return listAuditLogs(ctx, s.queries, filter)
}

// ListAuditLogs returns audit entries within a transaction.
func (t *Tx) ListAuditLogs(ctx context.Context, filter AuditFilter) ([]domain.AuditLog, error) {
	return listAuditLogs(ctx, t.queries, filter)
}

func listAuditLogs(ctx context.Context, q *sqlc.Queries, filter AuditFilter) ([]domain.AuditLog, error) {
	var actor interface{}
	if filter.Actor != "" {
		actor = filter.Actor
	}
	var action interface{}
	if filter.Action != "" {
		action = filter.Action
	}
	var targetType interface{}
	if filter.TargetType != "" {
		targetType = filter.TargetType
	}
	var targetID interface{}
	if filter.TargetID != "" {
		targetID = filter.TargetID
	}
	var from interface{}
	if filter.From != nil {
		from = *filter.From
	}
	var to interface{}
	if filter.To != nil {
		to = *filter.To
	}

	rows, err := q.ListAuditLogs(ctx, sqlc.ListAuditLogsParams{
		Actor:      actor,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		From:       from,
		To:         to,
		Limit:      int64(filter.Limit),
		Offset:     int64(filter.Offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}

	entries := make([]domain.AuditLog, 0, len(rows))
	for _, row := range rows {
		meta := map[string]any{}
		if strings.TrimSpace(row.Metadata) != "" {
			if err := json.Unmarshal([]byte(row.Metadata), &meta); err != nil {
				return nil, fmt.Errorf("decode metadata: %w", err)
			}
		}
		entries = append(entries, domain.AuditLog{
			ID:         row.ID,
			Actor:      row.Actor,
			Action:     row.Action,
			TargetType: row.TargetType,
			TargetID:   row.TargetID,
			Metadata:   meta,
			CreatedAt:  row.CreatedAt,
		})
	}
	return entries, nil
}

// Reveal audit --------------------------------------------------------------

// CreateRevealAudit records secret reveal information.
func (s *Store) CreateRevealAudit(ctx context.Context, credentialID, actor, reason string) error {
	return createRevealAudit(ctx, s.queries, credentialID, actor, reason)
}

// CreateRevealAudit records secret reveal information within a transaction.
func (t *Tx) CreateRevealAudit(ctx context.Context, credentialID, actor, reason string) error {
	return createRevealAudit(ctx, t.queries, credentialID, actor, reason)
}

func createRevealAudit(ctx context.Context, q *sqlc.Queries, credentialID, actor, reason string) error {
	var reasonPtr *string
	if strings.TrimSpace(reason) != "" {
		reasonPtr = &reason
	}
	return q.CreateRevealAudit(ctx, sqlc.CreateRevealAuditParams{
		ID:           uuid.NewString(),
		CredentialID: credentialID,
		Actor:        actor,
		Reason:       reasonPtr,
	})
}

// App tokens ---------------------------------------------------------------

// AppTokenFilter scopes app token queries.
type AppTokenFilter struct {
	IncludeRevoked bool
	Limit          int32
	Offset         int32
}

// CreateAppToken creates a machine token outside a transaction.
func (s *Store) CreateAppToken(ctx context.Context, token domain.AppToken) (*domain.AppToken, error) {
	return createAppToken(ctx, s.queries, token)
}

// CreateAppToken creates a machine token inside a transaction.
func (t *Tx) CreateAppToken(ctx context.Context, token domain.AppToken) (*domain.AppToken, error) {
	return createAppToken(ctx, t.queries, token)
}

func createAppToken(ctx context.Context, q *sqlc.Queries, token domain.AppToken) (*domain.AppToken, error) {
	if token.ID == "" {
		token.ID = uuid.NewString()
	}
	if err := q.CreateAppToken(ctx, sqlc.CreateAppTokenParams{
		ID:     token.ID,
		Name:   token.Name,
		Scopes: strings.Join(token.Scopes, ","),
		Hash:   token.Hash,
	}); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, errs.New(errs.CodeConflict, "app token name exists")
		}
		return nil, fmt.Errorf("create app token: %w", err)
	}
	return getAppTokenByID(ctx, q, token.ID)
}

// GetAppTokenByID fetches machine token by identifier.
func (s *Store) GetAppTokenByID(ctx context.Context, id string) (*domain.AppToken, error) {
	return getAppTokenByID(ctx, s.queries, id)
}

// GetAppTokenByID fetches machine token by identifier within a transaction.
func (t *Tx) GetAppTokenByID(ctx context.Context, id string) (*domain.AppToken, error) {
	return getAppTokenByID(ctx, t.queries, id)
}

func getAppTokenByID(ctx context.Context, q *sqlc.Queries, id string) (*domain.AppToken, error) {
	row, err := q.GetAppTokenByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.New(errs.CodeNotFound, "app token not found")
		}
		return nil, fmt.Errorf("get app token: %w", err)
	}
	return mapAppToken(row), nil
}

// GetAppTokenByName fetches machine token by name.
func (s *Store) GetAppTokenByName(ctx context.Context, name string) (*domain.AppToken, error) {
	return getAppTokenByName(ctx, s.queries, name)
}

// GetAppTokenByName fetches machine token by name within a transaction.
func (t *Tx) GetAppTokenByName(ctx context.Context, name string) (*domain.AppToken, error) {
	return getAppTokenByName(ctx, t.queries, name)
}

func getAppTokenByName(ctx context.Context, q *sqlc.Queries, name string) (*domain.AppToken, error) {
	row, err := q.GetAppTokenByName(ctx, name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.New(errs.CodeNotFound, "app token not found")
		}
		return nil, fmt.Errorf("get app token by name: %w", err)
	}
	return mapAppToken(row), nil
}

// ListAppTokens lists machine tokens with filter.
func (s *Store) ListAppTokens(ctx context.Context, filter AppTokenFilter) ([]domain.AppToken, error) {
	return listAppTokens(ctx, s.queries, filter)
}

// ListAppTokens lists machine tokens in transaction scope.
func (t *Tx) ListAppTokens(ctx context.Context, filter AppTokenFilter) ([]domain.AppToken, error) {
	return listAppTokens(ctx, t.queries, filter)
}

func listAppTokens(ctx context.Context, q *sqlc.Queries, filter AppTokenFilter) ([]domain.AppToken, error) {
	include := 0
	if filter.IncludeRevoked {
		include = 1
	}
	rows, err := q.ListAppTokens(ctx, sqlc.ListAppTokensParams{
		IncludeRevoked: include,
		Limit:          int64(filter.Limit),
		Offset:         int64(filter.Offset),
	})
	if err != nil {
		return nil, fmt.Errorf("list app tokens: %w", err)
	}
	result := make([]domain.AppToken, 0, len(rows))
	for _, row := range rows {
		result = append(result, *mapAppToken(row))
	}
	return result, nil
}

// RevokeAppToken sets revoked timestamp for a machine token.
func (s *Store) RevokeAppToken(ctx context.Context, id string) error {
	return s.queries.RevokeAppToken(ctx, id)
}

// RevokeAppToken sets revoked timestamp for a machine token inside transaction.
func (t *Tx) RevokeAppToken(ctx context.Context, id string) error {
	return t.queries.RevokeAppToken(ctx, id)
}

// Helpers -------------------------------------------------------------------

func encodeTags(tags []string) (string, error) {
	if len(tags) == 0 {
		return "[]", nil
	}
	payload, err := json.Marshal(tags)
	if err != nil {
		return "", fmt.Errorf("encode tags: %w", err)
	}
	return string(payload), nil
}

func parseTags(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var tags []string
	if err := json.Unmarshal([]byte(raw), &tags); err != nil {
		return nil, fmt.Errorf("decode tags: %w", err)
	}
	return tags, nil
}

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func mapAppToken(row sqlc.AppToken) *domain.AppToken {
	var scopes []string
	if strings.TrimSpace(row.Scopes) != "" {
		scopes = strings.Split(row.Scopes, ",")
	}
	return &domain.AppToken{
		ID:        row.ID,
		Name:      row.Name,
		Scopes:    scopes,
		Hash:      row.Hash,
		CreatedAt: row.CreatedAt,
		RevokedAt: row.RevokedAt,
	}
}
