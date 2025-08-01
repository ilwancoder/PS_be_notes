package seeding

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// Run executes initial data seeding.
func Run(pool *pgxpool.Pool, logg *zap.Logger) error {
	ctx := context.Background()

	// Prepare admin user credentials.
	email := "admin@example.com"
	plainPwd := "admin123"

	hash, err := bcrypt.GenerateFromPassword([]byte(plainPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	var exists bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)`, email).Scan(&exists); err != nil {
		return err
	}

	if !exists {
		if _, err := pool.Exec(ctx, `INSERT INTO users (email, password_hash, role, status) VALUES ($1, $2, 'admin', 'active')`, email, string(hash)); err != nil {
			return err
		}
	}

	logg.Info("Database seeding completed")
	return nil
}
