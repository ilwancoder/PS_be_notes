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

func (r *Repository) Create(u *auth.User) error {
	_, err := r.pool.Exec(context.Background(), `
		INSERT INTO users (email, password_hash) VALUES ($1, $2)
	`, u.Email, u.PasswordHash)
	return err
}

func (r *Repository) FindByEmail(email string) (*auth.User, error) {
	user := &auth.User{}
	err := r.pool.QueryRow(context.Background(), `
		SELECT id, email, password_hash, role FROM users WHERE email = $1
	`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return user, nil
}

func (r *Repository) CreateLoginActivity(activity *auth.LoginActivity) error {
	_, err := r.pool.Exec(context.Background(), `
		INSERT INTO login_activities (user_id, user_agent, ip) VALUES ($1, $2, $3)
	`, activity.UserID, activity.UserAgent, activity.IP)
	return err
}
