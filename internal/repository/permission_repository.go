package repository

import (
	"context"

	"saas-boilerplate/internal/model"
)

// PermissionRepository manages the responsibility matrix (role × module × actions).
type PermissionRepository interface {
	// Matrix returns every role_permission row joined with role and module names.
	Matrix(ctx context.Context) ([]MatrixRow, error)
	// Upsert creates or updates a single cell in the matrix.
	Upsert(ctx context.Context, p model.Permission) error
}

// MatrixRow is a flattened view used to render the responsibility matrix page.
type MatrixRow struct {
	RoleID     int64
	RoleName   string
	ModuleID   int64
	ModuleName string
	ModuleSlug string
	CanRead    bool
	CanWrite   bool
	CanDelete  bool
}
