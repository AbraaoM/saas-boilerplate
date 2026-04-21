package model

// Permission is one cell in the responsibility matrix:
// what a specific role can do inside a specific module.
type Permission struct {
	RoleID    int64
	ModuleID  int64
	CanRead   bool
	CanWrite  bool
	CanDelete bool
}
