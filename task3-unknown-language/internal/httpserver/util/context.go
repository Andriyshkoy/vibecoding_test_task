// Package util provides HTTP helpers shared by handlers and middleware.
package util

import (
	"context"

	"github.com/andriyshkoy/apikeys-vault/internal/services"
)

type contextKey string

const (
	requestIDKey contextKey = "request_id"
	actorKey     contextKey = "actor_context"
)

// WithRequestID stores request id in context.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// RequestIDFrom extracts request id if present.
func RequestIDFrom(ctx context.Context) string {
	if val, ok := ctx.Value(requestIDKey).(string); ok {
		return val
	}
	return ""
}

// WithAccessContext stores access context.
func WithAccessContext(ctx context.Context, ac services.AccessContext) context.Context {
	return context.WithValue(ctx, actorKey, ac)
}

// AccessContextFrom retrieves access context from context.
func AccessContextFrom(ctx context.Context) services.AccessContext {
	if val, ok := ctx.Value(actorKey).(services.AccessContext); ok {
		return val
	}
	return services.AccessContext{}
}
