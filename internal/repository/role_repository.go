package repository

import (
	"context"

	"saas-boilerplate/internal/model"
)

// RoleRepository defines all persistence operations for roles.
type RoleRepository interface {
	FindByID(ctx context.Context, id int64) (*model.Role, error)
	FindByName(ctx context.Context, name string) (*model.Role, error)
	List(ctx context.Context) ([]model.Role, error)
	Create(ctx context.Context, r *model.Role) error // sets r.ID on success
	Update(ctx context.Context, r *model.Role) error
	Delete(ctx context.Context, id int64) error
}
