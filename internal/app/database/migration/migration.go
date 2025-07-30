package migration

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go.uber.org/zap"
)

func Run(dbURL string, logg *zap.Logger) error {
	// Check if migrations directory exists
	migrationsDir := "./migrations"
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		return fmt.Errorf("migrations directory does not exist: %s", migrationsDir)
	}

	// Get absolute path for logging
	absPath, _ := filepath.Abs(migrationsDir)
	
	// Use relative path for golang-migrate (works better on Windows)
	sourceURL := fmt.Sprintf("file://%s", migrationsDir)

	logg.Info("Migration setup", 
		zap.String("migrations_dir", migrationsDir),
		zap.String("absolute_path", absPath),
		zap.String("source_url", sourceURL))

	// Create migrate instance
	m, err := migrate.New(sourceURL, dbURL)
	if err != nil {
		logg.Error("Failed to create migrate instance", 
			zap.Error(err),
			zap.String("source_url", sourceURL),
			zap.String("database_url", dbURL))
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	// Run migrations
	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			logg.Info("No migration changes detected")
			return nil
		}
		logg.Error("Migration failed", zap.Error(err))
		return fmt.Errorf("migration failed: %w", err)
	}

	logg.Info("Migrations applied successfully")
	return nil
}
