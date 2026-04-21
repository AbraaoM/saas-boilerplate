package model

import "time"

// UserPermission is the aggregated effective permission for a user in one module.
// Computed as the union (bool_or) of all roles the user holds.
type UserPermission struct {
	ModuleSlug string
	CanRead    bool
	CanWrite   bool
	CanDelete  bool
}

// User represents an authenticated user of the application.
type User struct {
	ID           int64
	Email        string
	Name         string
	PasswordHash string
	Roles        []Role
	Permissions  []UserPermission // aggregated effective permissions
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Can checks whether the user has the given action on a module slug.
// action must be "read", "write", or "delete".
func (u *User) Can(moduleSlug, action string) bool {
	for _, p := range u.Permissions {
		if p.ModuleSlug != moduleSlug {
			continue
		}
		switch action {
		case "read":
			return p.CanRead
		case "write":
			return p.CanWrite
		case "delete":
			return p.CanDelete
		}
	}
	return false
}

// HasRole returns true if the user holds the named role.
func (u *User) HasRole(name string) bool {
	for _, r := range u.Roles {
		if r.Name == name {
			return true
		}
	}
	return false
}
