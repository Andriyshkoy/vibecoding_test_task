package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/internal/services/crypto"
	"github.com/andriyshkoy/apikeys-vault/internal/testutil"
)

func TestCredentialServiceCreateReveal(t *testing.T) {
	db := testutil.SetupDB(t)
	store := repo.New(db)
	ctx := context.Background()

	validator := testutil.Validator(t, services.RegisterValidations)
	manager, err := crypto.NewManagerFromString("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("crypto manager: %v", err)
	}

	credSvc := services.NewCredentialService(store, manager, validator, nil, nil)

	provider, err := store.CreateProvider(ctx, domain.Provider{Name: "Github"})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	expires := time.Now().Add(48 * time.Hour)
	actor := services.AccessContext{Actor: "admin", Roles: []services.Role{services.RoleAdmin}}
	created, err := credSvc.Create(ctx, actor, services.CreateCredentialInput{
		ProviderID:   provider.ID,
		Env:          "prod",
		KeyName:      "GITHUB_TOKEN",
		Value:        "super-secret-value",
		Tags:         []string{"prod", "deployment"},
		ExpiresAt:    &expires,
		RotationHint: "rotate quarterly",
	})
	if err != nil {
		t.Fatalf("create credential: %v", err)
	}
	if created.MaskHint == "" {
		t.Fatal("expected mask hint")
	}

	listed, err := credSvc.List(ctx, services.ListCredentialsInput{Limit: 10})
	if err != nil {
		t.Fatalf("list credentials: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected single credential, got %d", len(listed))
	}

	reveal, err := credSvc.Reveal(ctx, actor, created.ID, "deployment")
	if err != nil {
		t.Fatalf("reveal: %v", err)
	}
	if reveal.Value != "super-secret-value" {
		t.Fatalf("unexpected value %q", reveal.Value)
	}

	if _, err := credSvc.Revoke(ctx, actor, created.ID); err != nil {
		t.Fatalf("revoke: %v", err)
	}
}
