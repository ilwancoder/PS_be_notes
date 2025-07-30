package middleware

import "github.com/gofiber/fiber/v3"

func RequireRole(requiredRole string) fiber.Handler {
	return func(c fiber.Ctx) error {
		role := c.Locals("role")
		if role != requiredRole {
			return fiber.NewError(fiber.StatusForbidden, "Insufficient permissions")
		}
		return c.Next()
	}
}
