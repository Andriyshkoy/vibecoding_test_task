package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/domain"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/dto"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/handlers"
	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/internal/repo"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
	"github.com/andriyshkoy/apikeys-vault/internal/services/crypto"
	"github.com/andriyshkoy/apikeys-vault/internal/testutil"
)

func TestCredentialHandlerCreate(t *testing.T) {
	db := testutil.SetupDB(t)
	store := repo.New(db)
	validator := testutil.Validator(t, services.RegisterValidations)
	manager, err := crypto.NewManagerFromString("0123456789abcdef0123456789abcdef")
	if err != nil {
		t.Fatalf("crypto manager: %v", err)
	}

	credSvc := services.NewCredentialService(store, manager, validator, nil, nil)
	handler := handlers.NewCredentialHandler(credSvc)

	provider, err := store.CreateProvider(context.Background(), domain.Provider{Name: "HTTP"})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	reqBody := dto.CreateCredentialRequest{
		ProviderID: provider.ID,
		Env:        "prod",
		KeyName:    "HTTP_TOKEN",
		Value:      "http-secret",
		Tags:       []string{"http"},
		ExpiresAt:  ptrTime(time.Now().Add(time.Hour)),
	}
	payload, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/credentials", bytes.NewReader(payload))
	req = req.WithContext(util.WithAccessContext(req.Context(), services.AccessContext{Actor: "tester", Roles: []services.Role{services.RoleAdmin}}))

	rec := httptest.NewRecorder()
	if err := handler.Create(rec, req); err != nil {
		t.Fatalf("handler error: %v", err)
	}
	if rec.Result().StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Result().StatusCode)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }
