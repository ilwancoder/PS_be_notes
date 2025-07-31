package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"simple-notes/internal/app/config"
	"simple-notes/internal/app/database/indexing"
	"simple-notes/internal/app/database/migration"
	"simple-notes/internal/app/database/seeding"
	"simple-notes/internal/app/logger"
	"simple-notes/internal/app/router"
	"simple-notes/internal/shared/db"
)

func main() {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Init logger
	logg := logger.New(cfg.Env == "development")

	// Connect to database
	pool, err := db.NewPool(cfg.DatabaseURL)
	if err != nil {
		logg.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	// Run database operations
	if err := runDatabaseOperations(cfg, pool, logg); err != nil {
		logg.Fatal("Failed to run database operations", zap.Error(err))
	}

	// Build Fiber app
	app := fiber.New(fiber.Config{
		AppName:        "Simple Notes API",
		ReadBufferSize: 16384, // Increased to handle larger headers
	})

	// Configure middleware
	setupMiddleware(app)

	// Setup routes using new router structure
	apiRouter := router.New(app, pool, logg, cfg)
	apiRouter.Setup()

	// Start server with graceful shutdown
	startServer(app, cfg, logg)
}

// runDatabaseOperations handles all database setup operations
func runDatabaseOperations(cfg *config.Config, pool *pgxpool.Pool, logg *zap.Logger) error {
	// Run migrations
	if err := migration.Run(cfg.DatabaseURL, logg); err != nil {
		return err
	}

	// Run seeding
	if err := seeding.Run(pool, logg); err != nil {
		return err
	}

	// Run indexing
	if err := indexing.Run(pool, logg); err != nil {
		return err
	}

	return nil
}

// setupMiddleware configures global middleware
func setupMiddleware(app *fiber.App) {
	// Enable CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization", "x-app-name", "x-app-version"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))
}

// startServer starts the server with graceful shutdown
func startServer(app *fiber.App, cfg *config.Config, logg *zap.Logger) {
	// Start server in goroutine
	go func() {
		logg.Info("Starting server", zap.String("port", cfg.Port))
		if err := app.Listen(":" + cfg.Port); err != nil {
			logg.Fatal("Server failed", zap.Error(err))
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	logg.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		logg.Error("Server shutdown error", zap.Error(err))
	} else {
		logg.Info("Server stopped gracefully")
	}
}
