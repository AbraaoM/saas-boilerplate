package controller

import (
	"net/http"
	"time"

	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/service"
	v "saas-boilerplate/internal/view"
)

// AuthController handles login and logout.
type AuthController struct {
	Auth *service.AuthService
}

// ShowLogin renders the login form (GET /login).
func (c *AuthController) ShowLogin(w http.ResponseWriter, r *http.Request) {
	// If already authenticated, redirect to dashboard.
	if middleware.GetUser(r.Context()) != nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	v.Render(w, r, "login", v.Data{Flash: v.PopFlash(w, r)})
}

// Login handles the login form submission (POST /login).
func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	user, err := c.Auth.Authenticate(r.Context(), email, password)
	if err != nil {
		v.Render(w, r, "login", v.Data{FormError: "Email ou senha inválidos."})
		return
	}

	sessionID, err := c.Auth.CreateSession(r.Context(), user.ID, 24*time.Hour)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int((24 * time.Hour).Seconds()),
	})

	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// Logout clears the session (POST /logout).
func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		_ = c.Auth.Logout(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
