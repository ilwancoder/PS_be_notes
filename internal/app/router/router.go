package router

import (
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"simple-notes/internal/app/config"
)

// Router holds all dependencies needed for routing
type Router struct {
	app  *fiber.App
	pool *pgxpool.Pool
	log  *zap.Logger
	cfg  *config.Config
}

// New creates a new router instance
func New(app *fiber.App, pool *pgxpool.Pool, log *zap.Logger, cfg *config.Config) *Router {
	return &Router{
		app:  app,
		pool: pool,
		log:  log,
		cfg:  cfg,
	}
}

// Setup configures all routes by access level
func (r *Router) Setup() {
	// Create API version group
	v1 := r.app.Group("/api/v1")

	// Setup route groups by access level
	r.setupPublicRoutes(v1)     // No authentication required
	r.setupProtectedRoutes(v1)  // JWT required (any role)
	r.setupAdminRoutes(v1)      // JWT + admin role required
	r.setupUserRoutes(v1)       // JWT + user role required (admin cannot access)
}
