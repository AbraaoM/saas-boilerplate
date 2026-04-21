package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"saas-boilerplate/internal/model"
	"saas-boilerplate/internal/repository"
)

type userRepo struct{ pool *pgxpool.Pool }

// NewUserRepository creates a Postgres-backed UserRepository.
func NewUserRepository(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepo{pool: pool}
}

func (r *userRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash, created_at, updated_at
		   FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, email, name, password_hash, created_at, updated_at
		   FROM users WHERE email = $1`, email)
	return scanUser(row)
}

func (r *userRepo) List(ctx context.Context) ([]model.User, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, email, name, password_hash, created_at, updated_at
		   FROM users ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash,
			&u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *userRepo) Create(ctx context.Context, u *model.User) error {
	return r.pool.QueryRow(ctx,
		`INSERT INTO users (email, name, password_hash)
		 VALUES ($1, $2, $3)
		 RETURNING id, created_at, updated_at`,
		u.Email, u.Name, u.PasswordHash,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
}

func (r *userRepo) Update(ctx context.Context, u *model.User) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET email=$1, name=$2, password_hash=$3, updated_at=NOW()
		  WHERE id=$4`,
		u.Email, u.Name, u.PasswordHash, u.ID)
	return err
}

func (r *userRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
	return err
}

// SetRoles replaces all roles for a user (delete + insert in a transaction).
func (r *userRepo) SetRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint

	if _, err = tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1`, userID); err != nil {
		return err
	}
	for _, rid := range roleIDs {
		if _, err = tx.Exec(ctx,
			`INSERT INTO user_roles (user_id, role_id) VALUES ($1,$2)`, userID, rid); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// LoadRoles populates u.Roles from the database.
func (r *userRepo) LoadRoles(ctx context.Context, u *model.User) error {
	rows, err := r.pool.Query(ctx,
		`SELECT ro.id, ro.name, ro.description, ro.created_at
		   FROM roles ro
		   JOIN user_roles ur ON ur.role_id = ro.id
		  WHERE ur.user_id = $1
		  ORDER BY ro.name`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	u.Roles = u.Roles[:0]
	for rows.Next() {
		var ro model.Role
		if err := rows.Scan(&ro.ID, &ro.Name, &ro.Description, &ro.CreatedAt); err != nil {
			return err
		}
		u.Roles = append(u.Roles, ro)
	}
	return rows.Err()
}

// LoadPermissions computes the union of permissions across all of the user's roles.
func (r *userRepo) LoadPermissions(ctx context.Context, u *model.User) error {
	rows, err := r.pool.Query(ctx,
		`SELECT m.slug,
		        bool_or(rp.can_read)   AS can_read,
		        bool_or(rp.can_write)  AS can_write,
		        bool_or(rp.can_delete) AS can_delete
		   FROM role_permissions rp
		   JOIN modules m ON m.id = rp.module_id
		   JOIN user_roles ur ON ur.role_id = rp.role_id
		  WHERE ur.user_id = $1
		  GROUP BY m.slug`, u.ID)
	if err != nil {
		return err
	}
	defer rows.Close()

	u.Permissions = u.Permissions[:0]
	for rows.Next() {
		var p model.UserPermission
		if err := rows.Scan(&p.ModuleSlug, &p.CanRead, &p.CanWrite, &p.CanDelete); err != nil {
			return err
		}
		u.Permissions = append(u.Permissions, p)
	}
	return rows.Err()
}

// scanUser reads a single user row.
func scanUser(row pgx.Row) (*model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}
