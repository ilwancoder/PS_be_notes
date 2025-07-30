package indexing

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func Run(pool *pgxpool.Pool, logg *zap.Logger) error {
	ctx := context.Background()

	// Example indexing logic (add indexes if not in migrations)
	_, err := pool.Exec(ctx, `
		CREATE INDEX IF NOT EXISTS idx_notes_user_id ON notes (user_id);
		CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
	`)
	if err != nil {
		return err
	}

	logg.Info("Database indexing completed")
	return nil
}
