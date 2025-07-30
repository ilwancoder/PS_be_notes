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

	pool, err := db.NewPool(cfg.DatabaseURL)
	if err != nil {
		logg.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	if err := migration.Run(cfg.DatabaseURL, logg); err != nil {
		logg.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Run seeding
	if err := seeding.Run(pool, logg); err != nil {
		logg.Fatal("Failed to run seeding", zap.Error(err))
	}

	// Run indexing
	if err := indexing.Run(pool, logg); err != nil {
		logg.Fatal("Failed to run indexing", zap.Error(err))
	}

	// Build Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Simple Notes API",
	})

	// Enable CORS
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	// Setup routes
	router.Setup(app, pool, logg, cfg)

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + cfg.Port); err != nil {
			logg.Fatal("Server failed", zap.Error(err))
		}
	}()

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	_ = <-c

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		logg.Error("Server shutdown error", zap.Error(err))
	}

	logg.Info("Server stopped gracefully")
}
