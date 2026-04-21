package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

// ErrInvalidCredentials is returned when email/password does not match.
var ErrInvalidCredentials = errors.New("invalid credentials")

// AuthService contains authentication business rules.
type AuthService struct {
	Users    repository.UserRepository
	Sessions repository.SessionRepository
}

// Authenticate validates user credentials and returns the user on success.
func (s *AuthService) Authenticate(ctx context.Context, email, password string) (*model.User, error) {
	user, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}
	if err := s.Users.LoadRoles(ctx, user); err != nil {
		return nil, err
	}
	if err := s.Users.LoadPermissions(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

// CreateSession creates a login session and returns the session ID.
func (s *AuthService) CreateSession(ctx context.Context, userID int64, ttl time.Duration) (string, error) {
	sessionID, err := generateSessionID()
	if err != nil {
		return "", err
	}
	sess := &model.Session{
		ID:        sessionID,
		UserID:    userID,
		ExpiresAt: time.Now().Add(ttl),
	}
	if err := s.Sessions.Create(ctx, sess); err != nil {
		return "", err
	}
	return sessionID, nil
}

// Logout invalidates the session if it exists.
func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	return s.Sessions.Delete(ctx, sessionID)
}

// LoadCurrentUserBySession returns the authenticated user with roles/permissions.
func (s *AuthService) LoadCurrentUserBySession(ctx context.Context, sessionID string) (*model.User, error) {
	sess, err := s.Sessions.FindByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.ExpiresAt.Before(time.Now()) {
		return nil, repository.ErrNotFound
	}

	user, err := s.Users.FindByID(ctx, sess.UserID)
	if err != nil {
		return nil, err
	}
	if err := s.Users.LoadRoles(ctx, user); err != nil {
		return nil, err
	}
	if err := s.Users.LoadPermissions(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func generateSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
