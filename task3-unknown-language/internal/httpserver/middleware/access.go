// Package middleware defines reusable HTTP middleware primitives.
package middleware

import (
	"net/http"
	"strings"

	"github.com/andriyshkoy/apikeys-vault/internal/httpserver/util"
	"github.com/andriyshkoy/apikeys-vault/internal/services"
)

// AccessContext middleware builds AccessContext from headers.
func AccessContext() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor := strings.TrimSpace(r.Header.Get("X-Actor"))
			if actor == "" {
				actor = "anonymous"
			}

			rolesHeader := strings.Split(r.Header.Get("X-Roles"), ",")
			roles := make([]services.Role, 0, len(rolesHeader))
			for _, role := range rolesHeader {
				r := strings.TrimSpace(strings.ToLower(role))
				if r == "" {
					continue
				}
				switch r {
				case string(services.RoleAdmin), string(services.RoleMember), string(services.RoleAutomation):
					roles = append(roles, services.Role(r))
				}
			}
			if len(roles) == 0 {
				roles = append(roles, services.RoleMember)
			}

			scopesHeader := strings.Split(r.Header.Get("X-Scopes"), ",")
			scopes := make([]string, 0, len(scopesHeader))
			for _, scope := range scopesHeader {
				s := strings.TrimSpace(strings.ToLower(scope))
				if s == "" {
					continue
				}
				scopes = append(scopes, s)
			}

			ctx := util.WithAccessContext(r.Context(), services.AccessContext{Actor: actor, Roles: roles, Scopes: scopes})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
