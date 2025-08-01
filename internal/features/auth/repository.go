package auth

import (
	"context"

	"simple-notes/internal/domain/auth"
	"simple-notes/internal/shared/errs"

	"github.com/jackc/pgx/v5/pgxpool"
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
		INSERT INTO users (email, password_hash, role, status) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id, created_at
	`
	return r.pool.QueryRow(context.Background(), query, u.Email, u.PasswordHash, u.Role, u.Status).
		Scan(&u.ID, &u.CreatedAt)
}

// FindByEmail - Find user by email for authentication
func (r *Repository) FindByEmail(email string) (*auth.User, error) {
	user := &auth.User{}
	query := `SELECT id, email, password_hash, role, status, created_at FROM users WHERE email = $1`
	err := r.pool.QueryRow(context.Background(), query, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.Status, &user.CreatedAt)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return user, nil
}

// FindByID - Find user by ID
func (r *Repository) FindByID(id string) (*auth.User, error) {
	user := &auth.User{}
	query := `SELECT id, email, password_hash, role, status, created_at FROM users WHERE id = $1`
	err := r.pool.QueryRow(context.Background(), query, id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.Status, &user.CreatedAt)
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
		RETURNING id, login_timestamp
	`
	return r.pool.QueryRow(context.Background(), query,
		activity.UserID, activity.UserAgent, activity.IP).
		Scan(&activity.ID, &activity.Timestamp)
}

// GetUserLoginHistory - Get user's login history (optional utility method)
func (r *Repository) GetUserLoginHistory(userID string, limit int) ([]*auth.LoginActivity, error) {
	query := `
		SELECT id, user_id, user_agent, ip, login_timestamp 
		FROM login_activities 
		WHERE user_id = $1 
		ORDER BY login_timestamp DESC 
		LIMIT $2
	`

	rows, err := r.pool.Query(context.Background(), query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []*auth.LoginActivity
	for rows.Next() {
		activity := &auth.LoginActivity{}
		err := rows.Scan(
			&activity.ID,
			&activity.UserID,
			&activity.UserAgent,
			&activity.IP,
			&activity.Timestamp,
		)
		if err != nil {
			return nil, err
		}
		activities = append(activities, activity)
	}

	return activities, rows.Err()
}

// GetLastLoginTime - Get user's last login time (utility method)
func (r *Repository) GetLastLoginTime(userID string) (*auth.LoginActivity, error) {
	activity := &auth.LoginActivity{}
	query := `
		SELECT id, user_id, user_agent, ip, login_timestamp 
		FROM login_activities 
		WHERE user_id = $1 
		ORDER BY login_timestamp DESC 
		LIMIT 1
	`

	err := r.pool.QueryRow(context.Background(), query, userID).
		Scan(&activity.ID, &activity.UserID, &activity.UserAgent, &activity.IP, &activity.Timestamp)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	return activity, nil
}
