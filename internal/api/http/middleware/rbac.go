package middleware

import (
	"fruit-store-api/internal/httpx"
	"net/http"
)

func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := RoleFromContext(r.Context())
		if !ok || role != "admin" {
			httpx.WriteError(w, http.StatusForbidden, httpx.ErrCodeForbidden, "insufficient permissions for this operation", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}
