package middleware

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
)

// RequestID middleware ensures each request has an ID header and context value.
func RequestID(headerName string) func(http.Handler) http.Handler {
	if headerName == "" {
		headerName = "X-Request-ID"
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := r.Header.Get(headerName)
			if reqID == "" {
				reqID = uuid.NewString()
			}
			ctx := util.WithRequestID(r.Context(), reqID)
			r = r.WithContext(ctx)
			w.Header().Set(headerName, reqID)
			next.ServeHTTP(w, r)
		})
	}
}
