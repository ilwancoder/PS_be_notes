package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"simple-notes/internal/domain/auth"
	"simple-notes/internal/shared/errs"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(p *pgxpool.Pool) *Repository {
	return &Repository{pool: p}
}

// Create - Create new user (for registration)
func (r *Repository) Create(u *auth.User) error {
	query := `
		INSERT INTO users (email, password_hash, role) 
		VALUES ($1, $2, $3) 
		RETURNING id, created_at
	`
	return r.pool.QueryRow(context.Background(), query, u.Email, u.PasswordHash, u.Role).
		Scan(&u.ID, &u.CreatedAt)
}

// FindByEmail - Find user by email for authentication
func (r *Repository) FindByEmail(email string) (*auth.User, error) {
	user := &auth.User{}
	query := `SELECT id, email, password_hash, role, created_at FROM users WHERE email = $1`
	err := r.pool.QueryRow(context.Background(), query, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return user, nil
}

// CreateLoginActivity - Track user login activity
func (r *Repository) CreateLoginActivity(activity *auth.LoginActivity) error {
	query := `
		INSERT INTO login_activities (user_id, user_agent, ip) 
		VALUES ($1, $2, $3)
		RETURNING id, timestamp
	`
	return r.pool.QueryRow(context.Background(), query, 
		activity.UserID, activity.UserAgent, activity.IP).
		Scan(&activity.ID, &activity.Timestamp)
}
