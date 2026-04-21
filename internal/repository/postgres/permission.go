package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

type permissionRepo struct{ pool *pgxpool.Pool }

// NewPermissionRepository creates a Postgres-backed PermissionRepository.
func NewPermissionRepository(pool *pgxpool.Pool) repository.PermissionRepository {
	return &permissionRepo{pool: pool}
}

// Matrix returns every combination of role × module with its permissions.
func (r *permissionRepo) Matrix(ctx context.Context) ([]repository.MatrixRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT ro.id, ro.name, m.id, m.name, m.slug,
		       COALESCE(rp.can_read,   false),
		       COALESCE(rp.can_write,  false),
		       COALESCE(rp.can_delete, false)
		  FROM roles ro
		 CROSS JOIN modules m
		  LEFT JOIN role_permissions rp
		         ON rp.role_id = ro.id AND rp.module_id = m.id
		 ORDER BY ro.name, m.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []repository.MatrixRow
	for rows.Next() {
		var row repository.MatrixRow
		if err := rows.Scan(
			&row.RoleID, &row.RoleName,
			&row.ModuleID, &row.ModuleName, &row.ModuleSlug,
			&row.CanRead, &row.CanWrite, &row.CanDelete,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// Upsert inserts or updates a single cell in the responsibility matrix.
func (r *permissionRepo) Upsert(ctx context.Context, p model.Permission) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO role_permissions (role_id, module_id, can_read, can_write, can_delete)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (role_id, module_id) DO UPDATE
		  SET can_read=$3, can_write=$4, can_delete=$5`,
		p.RoleID, p.ModuleID, p.CanRead, p.CanWrite, p.CanDelete)
	return err
}
