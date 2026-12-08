package middleware

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type RoleFinder interface {
	FindRoleNameByUserID(ctx context.Context, userID int64) (string, error)
}

func RoleMiddleware(
	roleRepo RoleFinder,
	allowedRoles ...string,
) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID, ok := c.Locals("user_id").(int64)
		if !ok || userID <= 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"success": false,
				"message": "User authentication is required",
			})
		}

		role, err := roleRepo.FindRoleNameByUserID(
			c.UserContext(),
			userID,
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"message": "Failed to verify user role",
			})
		}

		role = strings.ToLower(strings.TrimSpace(role))

		for _, allowedRole := range allowedRoles {
			if role == strings.ToLower(strings.TrimSpace(allowedRole)) {
				return c.Next()
			}
		}

		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"success": false,
			"message": "You do not have permission to access this resource",
		})
	}
}
