/*
PUBLIC ROUTES
=============
Routes yang bisa diakses oleh siapa saja tanpa perlu authentication.
Tidak memerlukan JWT token atau role apapun.

Fungsi:
- Authentication (register, login, refresh token)
- Public information endpoints
- Health checks
- Documentation

Middleware: None (public access)
*/

package router

import (
	"github.com/gofiber/fiber/v3"
	"simple-notes/internal/features/auth"
)

// setupPublicRoutes configures public routes that don't require authentication
func (r *Router) setupPublicRoutes(v1 fiber.Router) {
	// Initialize auth dependencies
	authRepo := auth.NewRepository(r.pool)
	authService := auth.NewService(authRepo, r.cfg.JWTSecret, r.log)
	authHandler := auth.NewHandler(authService)

	// Public auth routes - only security functions
	authGroup := v1.Group("/auth")
	{
		authGroup.Post("/register", authHandler.Register)
		authGroup.Post("/login", authHandler.Login)
		authGroup.Post("/refresh", authHandler.Refresh)
		// No logout endpoint - handled manually on frontend
	}

	r.log.Info("Public routes configured")
}
