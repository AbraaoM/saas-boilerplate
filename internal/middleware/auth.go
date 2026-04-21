// Package middleware provides HTTP middleware functions.
package middleware

import (
	"context"
	"net/http"
	"time"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

// contextKey is an unexported type to avoid collisions in context values.
type contextKey string

const contextKeyUser contextKey = "user"

// Auth holds the dependencies needed by authentication middleware.
type Auth struct {
	Sessions repository.SessionRepository
	Users    repository.UserRepository
}

// RequireAuthAPI wraps a handler and ensures the request has an authenticated user.
// If not authenticated, it responds with HTTP 401 instead of redirecting.
func (a *Auth) RequireAuthAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := a.userFromRequest(r)
		if err != nil || user == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), contextKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireAuth wraps a handler and ensures the request comes from a logged-in user.
// If not authenticated, it redirects to /login.
func (a *Auth) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, err := a.userFromRequest(r)
		if err != nil || user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Store the authenticated user in the request context so controllers can access it.
		ctx := context.WithValue(r.Context(), contextKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetUser retrieves the authenticated user from the context.
// Returns nil if no user is stored (i.e., the middleware was not applied).
func GetUser(ctx context.Context) *model.User {
	u, _ := ctx.Value(contextKeyUser).(*model.User)
	return u
}

// userFromRequest reads the session cookie, validates the session, and loads the user.
func (a *Auth) userFromRequest(r *http.Request) (*model.User, error) {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil, nil // no cookie = not logged in (not an error)
	}

	sess, err := a.Sessions.FindByID(r.Context(), cookie.Value)
	if err != nil {
		return nil, nil // invalid or expired session
	}
	if sess.ExpiresAt.Before(time.Now()) {
		return nil, nil // expired
	}

	user, err := a.Users.FindByID(r.Context(), sess.UserID)
	if err != nil {
		return nil, err
	}

	if err := a.Users.LoadRoles(r.Context(), user); err != nil {
		return nil, err
	}
	if err := a.Users.LoadPermissions(r.Context(), user); err != nil {
		return nil, err
	}

	return user, nil
}
