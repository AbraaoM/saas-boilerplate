package repository

import (
	"context"

	"saas-boilerplate/internal/model"
)

// UserRepository defines all persistence operations for users.
type UserRepository interface {
	FindByID(ctx context.Context, id int64) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	List(ctx context.Context) ([]model.User, error)
	Create(ctx context.Context, u *model.User) error        // sets u.ID on success
	Update(ctx context.Context, u *model.User) error
	Delete(ctx context.Context, id int64) error
	SetRoles(ctx context.Context, userID int64, roleIDs []int64) error
	LoadRoles(ctx context.Context, u *model.User) error
	LoadPermissions(ctx context.Context, u *model.User) error
}
