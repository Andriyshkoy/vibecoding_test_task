package middleware

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
)

// Logging middleware logs request duration and status.
func Logging(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			srw := &statusResponseWriter{ResponseWriter: w, status: http.StatusOK}
			start := time.Now()
			next.ServeHTTP(srw, r)
			duration := time.Since(start)

			logger.InfoContext(r.Context(), "request completed",
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.String("request_id", util.RequestIDFrom(r.Context())),
				slog.Int("status", srw.status),
				slog.String("duration", duration.String()),
			)
		})
	}
}

type statusResponseWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusResponseWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
