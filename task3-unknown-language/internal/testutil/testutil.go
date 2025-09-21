// Package testutil hosts utilities for integration tests.
package testutil

import (
	"context"
	"database/sql"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/go-playground/validator/v10"

	"github.com/andriyshkoy/apikeys-vault/internal/db"
	"github.com/andriyshkoy/apikeys-vault/pkg/validate"
)

// SetupDB creates in-memory SQLite database with migrations applied.
func SetupDB(t *testing.T) *sql.DB {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	options := db.Options{
		Path:            path,
		MaxOpenConns:    1,
		MaxIdleConns:    1,
		ConnMaxLifetime: 0,
		BusyTimeout:     0,
	}
	dbConn, err := db.Open(context.Background(), options)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.ApplyMigrations(dbConn); err != nil {
		_ = dbConn.Close()
		t.Fatalf("apply migrations: %v", err)
	}
	// reopen connection to avoid closed handle by migrate driver
	_ = dbConn.Close()
	dbConn, err = db.Open(context.Background(), options)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	t.Cleanup(func() {
		_ = dbConn.Close()
	})
	return dbConn
}

// Validator returns configured validator with custom registrations.
func Validator(t *testing.T, register func(*validator.Validate) error) *validator.Validate {
	t.Helper()
	v := validate.Validator()
	if register != nil {
		if err := register(v); err != nil {
			t.Fatalf("register validations: %v", err)
		}
	}
	return v
}

// NoopLogger returns silent logger for tests.
func NoopLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
