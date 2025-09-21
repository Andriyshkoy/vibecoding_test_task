package services_test

import (
	"context"
	"testing"

	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/internal/testutil"
)

func TestTokenServiceCreateAndVerify(t *testing.T) {
	db := testutil.SetupDB(t)
	store := repo.New(db)
	validator := testutil.Validator(t, services.RegisterValidations)
	svc := services.NewTokenService(store, validator)
	ctx := context.Background()

	actor := services.AccessContext{Actor: "admin"}
	res, err := svc.Create(ctx, actor, services.CreateTokenInput{Name: "deployer", Scopes: []string{"read:credentials"}})
	if err != nil {
		t.Fatalf("create token: %v", err)
	}

	if res.Plaintext == "" {
		t.Fatal("expected plaintext token")
	}

	verified, err := svc.Verify(ctx, res.Token.ID, res.Plaintext)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if verified.Name != "deployer" {
		t.Fatalf("unexpected token name")
	}

	if err := svc.Bootstrap(ctx, "bootstrap", "secret", []string{"read:credentials"}); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
}
