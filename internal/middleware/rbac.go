package middleware

import (
	"net/http"
)

// RequirePermission returns a middleware that denies access if the logged-in
// user does not have the required action on a module.
//
// Usage:
//
//	mux.Handle("GET /users", rbac.RequirePermission("users", "read")(handler))
func RequirePermission(moduleSlug, action string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUser(r.Context())
			if user == nil || !user.Can(moduleSlug, action) {
				http.Error(w, "403 Forbidden — você não tem permissão para isto.", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
