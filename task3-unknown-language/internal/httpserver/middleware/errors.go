package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/pkg/errs"
)

// HandlerFunc represents handler returning error.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// ErrorHandler converts HandlerFunc into http.Handler and renders JSON errors.
func ErrorHandler(logger *slog.Logger, next HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := next(w, r)
		if err == nil {
			return
		}

		status := http.StatusInternalServerError
		code := errs.CodeInternal
		message := "internal error"

		var appErr *errs.AppError
		if errors.As(err, &appErr) {
			code = appErr.Code
			message = appErr.Message
			switch appErr.Code {
			case errs.CodeInvalid:
				status = http.StatusBadRequest
			case errs.CodeNotFound:
				status = http.StatusNotFound
			case errs.CodeConflict:
				status = http.StatusConflict
			case errs.CodeForbidden:
				status = http.StatusForbidden
			case errs.CodeUnauthorized:
				status = http.StatusUnauthorized
			default:
				status = http.StatusInternalServerError
			}
		} else {
			logger.ErrorContext(r.Context(), "unexpected error", slog.Any("error", err))
		}

		resp := map[string]any{
			"error": map[string]any{
				"code":    code,
				"message": message,
			},
			"request_id": util.RequestIDFrom(r.Context()),
		}
		util.WriteJSON(w, status, resp)
	}
}
