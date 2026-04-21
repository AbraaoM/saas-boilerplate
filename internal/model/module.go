package model

import "time"

// Module represents a functional area of the application.
// Slugs are used in code to check permissions (e.g. "users", "dashboard").
type Module struct {
	ID          int64
	Name        string
	Slug        string
	Description string
	CreatedAt   time.Time
}
