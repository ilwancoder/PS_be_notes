/*
PROTECTED ROUTES
================
Routes yang bisa diakses oleh siapa saja yang memiliki JWT token valid.
Tidak peduli role (admin, user, dll) - yang penting authenticated.

Fungsi:
- Notes CRUD operations (user hanya bisa akses notes milik sendiri)
- Profile management
- General authenticated operations

Middleware: JWT only
*/

package router

import (
	"github.com/gofiber/fiber/v3"
	"simple-notes/internal/app/middleware"
	"simple-notes/internal/features/notes"
)

// setupProtectedRoutes configures routes that require authentication
func (r *Router) setupProtectedRoutes(v1 fiber.Router) {
	// Initialize notes dependencies
	notesRepo := notes.NewRepository(r.pool)
	notesService := notes.NewService(notesRepo, r.log)
	notesHandler := notes.NewHandler(notesService)

	// Protected notes routes (accessible by any authenticated user)
	notesGroup := v1.Group("/notes", middleware.JWT(r.cfg.JWTSecret))
	{
		notesGroup.Post("/", notesHandler.Create)
		notesGroup.Get("/", notesHandler.List)
		notesGroup.Get("/:id", notesHandler.Get)
		notesGroup.Put("/:id", notesHandler.Update)
		notesGroup.Delete("/:id", notesHandler.Delete)
	}

	r.log.Info("Protected routes configured")
}
