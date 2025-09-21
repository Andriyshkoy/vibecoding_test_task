// Package observability exposes logging and metrics utilities.
package observability

import (
	"log/slog"
	"os"
	"strings"

	"github.com/lmittmann/tint"
)

// NewLogger configures slog logger based on environment.
func NewLogger(env string) *slog.Logger {
	var handler slog.Handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	if strings.EqualFold(env, "development") {
		handler = tint.NewHandler(os.Stdout, &tint.Options{Level: slog.LevelDebug})
	}
	return slog.New(handler)
}
