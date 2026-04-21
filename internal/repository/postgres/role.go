package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

type roleRepo struct{ pool *pgxpool.Pool }

// NewRoleRepository creates a Postgres-backed RoleRepository.
func NewRoleRepository(pool *pgxpool.Pool) repository.RoleRepository {
	return &roleRepo{pool: pool}
}

func (r *roleRepo) FindByID(ctx context.Context, id int64) (*model.Role, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, name, description, created_at FROM roles WHERE id=$1`, id)
	var ro model.Role
	err := row.Scan(&ro.ID, &ro.Name, &ro.Description, &ro.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &ro, nil
}

func (r *roleRepo) FindByName(ctx context.Context, name string) (*model.Role, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, name, description, created_at FROM roles WHERE name=$1`, name)
	var ro model.Role
	err := row.Scan(&ro.ID, &ro.Name, &ro.Description, &ro.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &ro, nil
}

func (r *roleRepo) List(ctx context.Context) ([]model.Role, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, created_at FROM roles ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []model.Role
	for rows.Next() {
		var ro model.Role
		if err := rows.Scan(&ro.ID, &ro.Name, &ro.Description, &ro.CreatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, ro)
	}
	return roles, rows.Err()
}

func (r *roleRepo) Create(ctx context.Context, ro *model.Role) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO roles (name, description) VALUES ($1,$2) RETURNING id, created_at`,
		ro.Name, ro.Description,
	).Scan(&ro.ID, &ro.CreatedAt)
}

func (r *roleRepo) Update(ctx context.Context, ro *model.Role) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE roles SET name=$1, description=$2 WHERE id=$3`,
		ro.Name, ro.Description, ro.ID)
	return err
}

func (r *roleRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM roles WHERE id=$1`, id)
	return err
}
