package model

import "time"

// Session tracks an authenticated user's browser session.
// The ID is a 64-char random hex string stored in an HTTP-only cookie.
type Session struct {
	ID        string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}
