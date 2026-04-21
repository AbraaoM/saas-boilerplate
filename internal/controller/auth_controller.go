package controller

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"golang.org/x/crypto/bcrypt"

	"saas-boilerplate/internal/middleware"
	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
	v "saas-boilerplate/internal/view"
)

// AuthController handles login and logout.
type AuthController struct {
	Users    repository.UserRepository
	Sessions repository.SessionRepository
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

	user, err := c.Users.FindByEmail(r.Context(), email)
	if err != nil {
		v.Render(w, r, "login", v.Data{FormError: "Email ou senha inválidos."})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		v.Render(w, r, "login", v.Data{FormError: "Email ou senha inválidos."})
		return
	}

	sessionID, err := generateSessionID()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	sess := &model.Session{
		ID:        sessionID,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	if err := c.Sessions.Create(r.Context(), sess); err != nil {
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
		_ = c.Sessions.Delete(r.Context(), cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// generateSessionID returns a cryptographically secure 64-char hex string.
func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
