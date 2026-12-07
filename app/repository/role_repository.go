package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoleRepository interface {
	FindRoleNameByUserID(ctx context.Context, userID int64) (string, error)
}

type roleRepository struct {
	db *pgxpool.Pool
}

func NewRoleRepository(db *pgxpool.Pool) RoleRepository {
	return &roleRepository{
		db: db,
	}
}

// FindRoleNameByUserID returns the role name of a user.
// Returns "" (empty string, nil error) when the user does not exist or
// has no role (users.role_id is nullable).
func (r *roleRepository) FindRoleNameByUserID(
	ctx context.Context,
	userID int64,
) (string, error) {
	query := `
		SELECT r.name
		FROM users u
		JOIN roles r ON r.id = u.role_id
		WHERE u.id = $1
	`

	var name string

	err := r.db.QueryRow(ctx, query, userID).Scan(&name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}

		return "", err
	}

	return name, nil
}
