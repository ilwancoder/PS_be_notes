/*
ADMIN ROUTES
============
Routes yang hanya bisa diakses oleh user dengan role "admin".
Memerlukan JWT token + role validation.

Fungsi:
- Dashboard management (statistics, analytics, system health)
- User management (CRUD operations untuk semua user)
- Notes management (akses ke semua notes dari semua user)
- System configuration dan monitoring

Middleware: JWT + RequireRole("admin")
*/

package router

import (
	"simple-notes/internal/app/middleware"
	"simple-notes/internal/features/dashboard"
	"simple-notes/internal/features/notes"
	"simple-notes/internal/features/user"

	"github.com/gofiber/fiber/v3"
)

// setupAdminRoutes configures routes that require admin privileges
func (r *Router) setupAdminRoutes(v1 fiber.Router) {
	// Initialize user dependencies for admin user management
	userRepo := user.NewRepository(r.pool)
	userService := user.NewService(userRepo, r.log)
	userHandler := user.NewHandler(userService)

	// Initialize notes dependencies for admin notes management
	notesRepo := notes.NewRepository(r.pool)
	notesService := notes.NewService(notesRepo, r.log)
	notesHandler := notes.NewHandler(notesService)

	// Initialize dashboard dependencies
	dashboardRepo := dashboard.NewRepository(r.pool)
	dashboardService := dashboard.NewService(dashboardRepo)
	dashboardHandler := dashboard.NewHandler(dashboardService)

	// Admin middleware chain
	adminMiddleware := []fiber.Handler{
		middleware.JWT(r.cfg.JWTSecret),
		middleware.RequireRole("admin"),
	}

	// Dashboard routes (admin only)
	dashboardGroup := v1.Group("/dashboard", adminMiddleware...)
	{
		// Main statistics endpoint
		// GET /api/v1/dashboard/statistics
		// Returns: Total Users, Active Users, Total Notes, Average Notes per User
		dashboardGroup.Get("/statistics", dashboardHandler.GetStatistics)

		// User analytics endpoint
		// GET /api/v1/dashboard/analytics/users
		// Returns: User registration trends, demographics, activity patterns
		dashboardGroup.Get("/analytics/users", dashboardHandler.GetUserAnalytics)

		// Notes analytics endpoint
		// GET /api/v1/dashboard/analytics/notes
		// Returns: Notes creation trends, activity patterns
		dashboardGroup.Get("/analytics/notes", dashboardHandler.GetNotesAnalytics)

		// System health monitoring
		// GET /api/v1/dashboard/health
		// Returns: Database status, system uptime, resource usage
		dashboardGroup.Get("/health", dashboardHandler.GetSystemHealth)

		// Recent activities log
		// GET /api/v1/dashboard/activities
		// Returns: Recent system activities and user actions
		dashboardGroup.Get("/activities", dashboardHandler.GetRecentActivities)

		// Dashboard configuration
		// GET /api/v1/dashboard/config
		// PUT /api/v1/dashboard/config
		dashboardGroup.Get("/config", dashboardHandler.GetDashboardConfig)
		dashboardGroup.Put("/config", dashboardHandler.UpdateDashboardConfig)
	}

	// User management routes (admin only)
	userGroup := v1.Group("/users", adminMiddleware...)
	{
		// Enhanced user list with statistics
		// GET /api/v1/users/stats
		// Returns: User list with Role, Status, Notes count, Last Login, Created date
		userGroup.Get("/stats", userHandler.ListUsersWithStats)

		// Basic user CRUD operations
		userGroup.Post("/", userHandler.CreateUser)              // Create new user
		userGroup.Get("/", userHandler.ListUsers)                // List all users (basic)
		userGroup.Get("/:id", userHandler.GetUser)               // Get user by ID
		userGroup.Put("/:id", userHandler.UpdateUser)            // Update user
		userGroup.Delete("/:id", userHandler.DeleteUser)         // Delete user
		userGroup.Patch("/:id/role", userHandler.ChangeUserRole) // Change user role
	}

	// Admin management routes
	adminGroup := v1.Group("/admin", adminMiddleware...)
	{
		// Notes management (delegated to notes handler)
		// GET /api/v1/admin/users/:userId/notes
		// Returns: All notes for specific user (admin access)
		adminGroup.Get("/users/:userId/notes", notesHandler.ListNotesByUser)
	}

	r.log.Info("Admin routes configured successfully")
	r.log.Info("Available admin endpoints:")
	r.log.Info("  - GET /api/v1/dashboard/statistics (Total Users, Active Users, Total Notes, Avg Notes)")
	r.log.Info("  - GET /api/v1/users/stats (User list with Role, Status, Notes count, Last Login)")
	r.log.Info("  - GET /api/v1/dashboard/analytics/users (User analytics and demographics)")
	r.log.Info("  - GET /api/v1/dashboard/analytics/notes (Notes analytics)")
	r.log.Info("  - GET /api/v1/dashboard/health (System health monitoring)")
}
