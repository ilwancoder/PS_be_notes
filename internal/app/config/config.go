package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Port        string
	Env         string
}

func Load() (*Config, error) {
	_ = godotenv.Load() // Ignore error if .env not found

	cfg := &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		JWTSecret:   getEnv("JWT_SECRET", "default-secret-key-for-dev"),
		Port:        getEnv("PORT", "3000"),
		Env:         getEnv("ENV", "production"),
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL must be set")
	}
	if cfg.JWTSecret == "default-secret-key-for-dev" {
		fmt.Println("WARNING: Using default JWT secret for development. Set JWT_SECRET in .env for production.")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
