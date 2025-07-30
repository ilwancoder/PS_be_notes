package config

import (
	"os"
	"errors"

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
		JWTSecret:   os.Getenv("JWT_SECRET"),
		Port:        getEnv("PORT", "3000"),
		Env:         getEnv("ENV", "production"),
	}

	if cfg.DatabaseURL == "" || cfg.JWTSecret == "" {
		return nil, errors.New("DATABASE_URL and JWT_SECRET must be set")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
