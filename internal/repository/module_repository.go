package repository

import (
	"context"

	"saas-boilerplate/internal/model"
)

// ModuleRepository defines all persistence operations for modules.
type ModuleRepository interface {
	List(ctx context.Context) ([]model.Module, error)
	FindByID(ctx context.Context, id int64) (*model.Module, error)
}
