package repo_test

import (
	"context"
	"testing"
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/testutil"
)

func TestStoreProviderLifecycle(t *testing.T) {
	db := testutil.SetupDB(t)
	store := repo.New(db)
	ctx := context.Background()

	provider, err := store.CreateProvider(ctx, domain.Provider{Name: "GitHub", Description: "code"})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	fetched, err := store.GetProviderByID(ctx, provider.ID)
	if err != nil {
		t.Fatalf("get provider: %v", err)
	}
	if fetched.Name != provider.Name {
		t.Fatalf("expected name %s, got %s", provider.Name, fetched.Name)
	}

	list, err := store.ListProviders(ctx, repo.ProviderFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list providers: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
}

func TestStoreCredentialLifecycle(t *testing.T) {
	db := testutil.SetupDB(t)
	store := repo.New(db)
	ctx := context.Background()

	provider, err := store.CreateProvider(ctx, domain.Provider{Name: "Slack"})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	expires := time.Now().Add(24 * time.Hour)
	cred, err := store.CreateCredential(ctx, repo.CredentialCreate{
		ProviderID:     provider.ID,
		Env:            domain.EnvironmentProd,
		KeyName:        "SLACK_TOKEN",
		ValueEncrypted: []byte("cipher"),
		MaskHint:       "abcd****",
		ExpiresAt:      &expires,
		Tags:           []string{"infra"},
	})
	if err != nil {
		t.Fatalf("create credential: %v", err)
	}

	listed, err := store.ListCredentials(ctx, repo.CredentialFilter{Limit: 10})
	if err != nil {
		t.Fatalf("list credentials: %v", err)
	}
	if len(listed) != 1 {
		t.Fatalf("expected 1 credential, got %d", len(listed))
	}

	secret, version, err := store.GetCredentialSecret(ctx, cred.ID)
	if err != nil {
		t.Fatalf("get secret: %v", err)
	}
	if string(secret) != "cipher" || version != 1 {
		t.Fatalf("unexpected secret or version")
	}

	if err := store.CreateRevealAudit(ctx, cred.ID, "tester", "integration test"); err != nil {
		t.Fatalf("create reveal audit: %v", err)
	}
}
