package model

import "time"

// Role is a named group of permissions assigned to users.
type Role struct {
	ID          int64
	Name        string
	Description string
	CreatedAt   time.Time
}
