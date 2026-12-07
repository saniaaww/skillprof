package service

import (
	"context"

	"github.com/saniaaww/skillprof/app/repository"
)

const RoleAdmin = "admin"

// isUserAdmin reports whether the user has the admin role.
// Users without a role (users.role_id NULL) are treated as non-admin.
func isUserAdmin(
	ctx context.Context,
	roleRepo repository.RoleRepository,
	userID int64,
) (bool, error) {
	role, err := roleRepo.FindRoleNameByUserID(ctx, userID)
	if err != nil {
		return false, err
	}

	return role == RoleAdmin, nil
}
