package service

import (
	"context"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

// RoleService contains role and permission matrix business logic.
type RoleService struct {
	Roles       repository.RoleRepository
	Permissions repository.PermissionRepository
}

func (s *RoleService) List(ctx context.Context) ([]model.Role, error) {
	return s.Roles.List(ctx)
}

func (s *RoleService) FindByID(ctx context.Context, id int64) (*model.Role, error) {
	return s.Roles.FindByID(ctx, id)
}

func (s *RoleService) Create(ctx context.Context, role *model.Role) error {
	return s.Roles.Create(ctx, role)
}

func (s *RoleService) Update(ctx context.Context, role *model.Role) error {
	return s.Roles.Update(ctx, role)
}

func (s *RoleService) Delete(ctx context.Context, id int64) error {
	return s.Roles.Delete(ctx, id)
}

func (s *RoleService) Matrix(ctx context.Context) ([]repository.MatrixRow, error) {
	return s.Permissions.Matrix(ctx)
}

func (s *RoleService) UpsertPermission(ctx context.Context, p model.Permission) error {
	return s.Permissions.Upsert(ctx, p)
}
