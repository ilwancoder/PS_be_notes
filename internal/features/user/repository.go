package user

import (
	"context"
	"database/sql"
	"time"

	"simple-notes/internal/domain/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(p *pgxpool.Pool) *Repository {
	return &Repository{pool: p}
}

// Create - Create new user (admin operation)
func (r *Repository) Create(user *auth.User) error {
	query := `
		INSERT INTO users (email, password_hash, role, status) 
		VALUES ($1, $2, $3, 'active') 
		RETURNING id, created_at, updated_at, status
	`
	return r.pool.QueryRow(context.Background(), query, user.Email, user.PasswordHash, user.Role).
		Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt, &user.Status)
}

// GetByEmail - Get user by email
func (r *Repository) GetByEmail(email string) (*auth.User, error) {
	user := &auth.User{}
	query := `SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE email = $1`
	err := r.pool.QueryRow(context.Background(), query, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	return user, err
}

// GetByID - Get user by ID
func (r *Repository) GetByID(id string) (*auth.User, error) {
	user := &auth.User{}
	query := `SELECT id, email, password_hash, role, created_at, updated_at FROM users WHERE id = $1`
	err := r.pool.QueryRow(context.Background(), query, id).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt, &user.UpdatedAt)
	return user, err
}

// ListAll - List all users with pagination (admin operation)
func (r *Repository) ListAll(limit, offset int) ([]*auth.User, error) {
	query := `
		SELECT id, email, role, created_at, updated_at 
		FROM users 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(context.Background(), query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*auth.User
	for rows.Next() {
		user := &auth.User{}
		if err := rows.Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

// ListAllWithStats - List all users with statistics (admin operation)
func (r *Repository) ListAllWithStats(limit, offset int) ([]UserWithStats, error) {
	// FIXED: Use login_timestamp instead of created_at for login_activities table
	// Based on migration 006_fix_login_activity_columns.up.sql
	query := `
		SELECT 
			u.id,
			u.email,
			u.role,
			u.created_at,
			u.updated_at,
			COALESCE(n.notes_count, 0) as notes_count,
			la.last_login,
			COALESCE(u.status, 'active') as status
		FROM users u
		LEFT JOIN (
			SELECT user_id, COUNT(*) as notes_count 
			FROM notes 
			GROUP BY user_id
		) n ON u.id = n.user_id
		LEFT JOIN (
			SELECT 
				user_id, 
				MAX(login_timestamp) as last_login
			FROM login_activities 
			GROUP BY user_id
		) la ON u.id = la.user_id
		ORDER BY u.created_at DESC 
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(context.Background(), query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []UserWithStats
	for rows.Next() {
		var user UserWithStats
		var lastLogin sql.NullTime

		if err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
			&user.NotesCount,
			&lastLogin,
			&user.Status,
		); err != nil {
			return nil, err
		}

		if lastLogin.Valid {
			user.LastLogin = &lastLogin.Time
		}

		users = append(users, user)
	}
	return users, nil
}

// CountUsers - Count total users
func (r *Repository) CountUsers() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM users`
	err := r.pool.QueryRow(context.Background(), query).Scan(&count)
	return count, err
}

// Update - Update user information
func (r *Repository) Update(user *auth.User) error {
	query := `
		UPDATE users 
		SET email = $2, password_hash = $3, role = $4, updated_at = NOW() 
		WHERE id = $1
		RETURNING updated_at
	`
	return r.pool.QueryRow(context.Background(), query,
		user.ID, user.Email, user.PasswordHash, user.Role).
		Scan(&user.UpdatedAt)
}

// UpdateRole - Update user role only
func (r *Repository) UpdateRole(userID, role string) (time.Time, error) {
	query := `UPDATE users SET role = $2, updated_at = NOW() WHERE id = $1 RETURNING updated_at`
	var updatedAt time.Time
	err := r.pool.QueryRow(context.Background(), query, userID, role).Scan(&updatedAt)
	return updatedAt, err
}

// Delete - Delete user
func (r *Repository) Delete(userID string) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.pool.Exec(context.Background(), query, userID)
	return err
}

// GetByIDWithStats - Get user with statistics by ID
func (r *Repository) GetByIDWithStats(id string) (*UserWithStats, error) {
	// FIXED: Use login_timestamp instead of created_at for login_activities table
	// Based on migration 006_fix_login_activity_columns.up.sql
	query := `
		SELECT 
			u.id,
			u.email,
			u.role,
			u.created_at,
			u.updated_at,
			COALESCE(n.notes_count, 0) as notes_count,
			la.last_login,
			COALESCE(u.status, 'active') as status
		FROM users u
		LEFT JOIN (
			SELECT user_id, COUNT(*) as notes_count 
			FROM notes 
			GROUP BY user_id
		) n ON u.id = n.user_id
		LEFT JOIN (
			SELECT 
				user_id, 
				MAX(login_timestamp) as last_login
			FROM login_activities 
			GROUP BY user_id
		) la ON u.id = la.user_id
		WHERE u.id = $1
	`

	var user UserWithStats
	var lastLogin sql.NullTime

	err := r.pool.QueryRow(context.Background(), query, id).Scan(
		&user.ID,
		&user.Email,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.NotesCount,
		&lastLogin,
		&user.Status,
	)
	if err != nil {
		return nil, err
	}

	if lastLogin.Valid {
		user.LastLogin = &lastLogin.Time
	}

	return &user, nil
}
