/*
USER ROUTES
===========
Routes yang khusus untuk user dengan role "user" saja.
Admin TIDAK BISA mengakses endpoints ini.

Fungsi:
- Profile management (view/edit profile sendiri)
- User-specific settings
- Personal preferences
- User-only features

Middleware: JWT + RequireRole("user")
*/

package router

import (
	"github.com/gofiber/fiber/v3"
	"simple-notes/internal/app/middleware"
)

// setupUserRoutes configures routes that are specific to regular users only
func (r *Router) setupUserRoutes(v1 fiber.Router) {
	// User middleware chain (JWT + user role only)
	userMiddleware := []fiber.Handler{
		middleware.JWT(r.cfg.JWTSecret),
		middleware.RequireRole("user"),
	}

	// User-specific routes (admin cannot access)
	userGroup := v1.Group("/user", userMiddleware...)
	{
		// Profile management (user can only manage their own profile)
		userGroup.Get("/profile", func(c fiber.Ctx) error {
			// TODO: Implement user profile handler
			return c.JSON(fiber.Map{"message": "Get user profile - user only"})
		})
		userGroup.Put("/profile", func(c fiber.Ctx) error {
			// TODO: Implement user profile update handler
			return c.JSON(fiber.Map{"message": "Update user profile - user only"})
		})
		
		// User settings
		userGroup.Get("/settings", func(c fiber.Ctx) error {
			// TODO: Implement user settings handler
			return c.JSON(fiber.Map{"message": "Get user settings - user only"})
		})
		userGroup.Put("/settings", func(c fiber.Ctx) error {
			// TODO: Implement user settings update handler
			return c.JSON(fiber.Map{"message": "Update user settings - user only"})
		})
	}

	r.log.Info("User routes configured")
}
