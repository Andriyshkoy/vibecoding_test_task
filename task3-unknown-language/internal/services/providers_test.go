package services_test

import (
	"context"
	"testing"

	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/internal/testutil"
)

func TestProviderServiceCreate(t *testing.T) {
	db := testutil.SetupDB(t)
	store := repo.New(db)
	validator := testutil.Validator(t, services.RegisterValidations)

	svc := services.NewProviderService(store, validator)
	ctx := context.Background()

	actor := services.AccessContext{Actor: "admin"}
	provider, err := svc.Create(ctx, actor, services.CreateProviderInput{Name: "Slack", Description: "chat"})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	list, err := svc.List(ctx, services.ListProvidersInput{Limit: 10})
	if err != nil {
		t.Fatalf("list providers: %v", err)
	}
	if len(list) != 1 || list[0].ID != provider.ID {
		t.Fatalf("expected provider in list")
	}
}
