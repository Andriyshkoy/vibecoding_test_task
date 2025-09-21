package middleware

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/andriyshkoy/apikeys-vault/internal/observability"
)

// Metrics middleware records request metrics.
func Metrics(metrics *observability.Metrics) func(http.Handler) http.Handler {
	if metrics == nil || !metrics.Enabled() {
		return func(next http.Handler) http.Handler { return next }
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srw := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(srw, r)
			pattern := routePattern(r)
			metrics.RecordRequest(pattern, srw.status)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}

func routePattern(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil {
		if pattern := rc.RoutePattern(); pattern != "" {
			return pattern
		}
	}
	return "unknown"
}
