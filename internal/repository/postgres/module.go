package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

type moduleRepo struct{ pool *pgxpool.Pool }

// NewModuleRepository creates a Postgres-backed ModuleRepository.
func NewModuleRepository(pool *pgxpool.Pool) repository.ModuleRepository {
	return &moduleRepo{pool: pool}
}

func (r *moduleRepo) List(ctx context.Context) ([]model.Module, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, slug, description, created_at FROM modules ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mods []model.Module
	for rows.Next() {
		var m model.Module
		if err := rows.Scan(&m.ID, &m.Name, &m.Slug, &m.Description, &m.CreatedAt); err != nil {
			return nil, err
		}
		mods = append(mods, m)
	}
	return mods, rows.Err()
}

func (r *moduleRepo) FindByID(ctx context.Context, id int64) (*model.Module, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, name, slug, description, created_at FROM modules WHERE id=$1`, id)
	var m model.Module
	err := row.Scan(&m.ID, &m.Name, &m.Slug, &m.Description, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}
