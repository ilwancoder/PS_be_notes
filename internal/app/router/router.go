package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"simple-notes/internal/app/config"
	"simple-notes/internal/app/middleware"
	"simple-notes/internal/features/admin"
	"simple-notes/internal/features/auth"
	"simple-notes/internal/features/dashboard"
	"simple-notes/internal/features/notes"
)

func Setup(app *fiber.App, pool *pgxpool.Pool, logg *zap.Logger, cfg *config.Config) {
	v1 := app.Group("/v1")

	// Auth 
	authRepo := auth.NewRepository(pool)
	authService := auth.NewService(authRepo, cfg.JWTSecret, logg)
	authHandler := auth.NewHandler(authService)

	// Notes
	notesRepo := notes.NewRepository(pool)
	notesService := notes.NewService(notesRepo, logg)
	notesHandler := notes.NewHandler(notesService)

	// Admin
	adminRepo := admin.NewRepository(pool)
	adminService := admin.NewService(adminRepo, logg)
	adminHandler := admin.NewHandler(adminService)

	// Dashboard
	dashboardRepo := dashboard.NewRepository(pool)
	dashboardService := dashboard.NewService(dashboardRepo)
	dashboardHandler := dashboard.NewHandler(dashboardService)

	v1.Post("/auth/register", authHandler.Register)
	v1.Post("/auth/login", authHandler.Login)
	v1.Post("/auth/refresh", authHandler.Refresh)

	// Notes routes (authenticated)
	notesGroup := v1.Group("/notes", middleware.JWT(cfg.JWTSecret))

	notesGroup.Post("/", notesHandler.Create)
	notesGroup.Get("/", notesHandler.List)
	notesGroup.Get("/:id", notesHandler.Get)
	notesGroup.Put("/:id", notesHandler.Update)
	notesGroup.Delete("/:id", notesHandler.Delete)

	// Dashboard routes (authenticated)
	dashboardGroup := v1.Group("/dashboard", middleware.JWT(cfg.JWTSecret))

	dashboardGroup.Get("/statistics", dashboardHandler.GetStatistics)
	dashboardGroup.Get("/analytics/users", dashboardHandler.GetUserAnalytics)
	dashboardGroup.Get("/analytics/notes", dashboardHandler.GetNotesAnalytics)
	dashboardGroup.Get("/health", dashboardHandler.GetSystemHealth)
	dashboardGroup.Get("/activities", dashboardHandler.GetRecentActivities)
	dashboardGroup.Get("/config", dashboardHandler.GetDashboardConfig)
	dashboardGroup.Put("/config", dashboardHandler.UpdateDashboardConfig)

	// Admin routes (authenticated + admin role)
	adminGroup := v1.Group("/admin", middleware.JWT(cfg.JWTSecret), middleware.RequireRole("admin"))

	adminGroup.Get("/users", adminHandler.ListUsers)
	adminGroup.Get("/users/:userId/notes", adminHandler.ListNotesByUser)
}
