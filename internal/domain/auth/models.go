package auth

import "time"

// ============================================================================
// AUTH DATABASE MODELS
// ============================================================================

// User represents the user entity in database
type User struct {
	ID           string    `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"` // Hidden from JSON response
	Role         string    `db:"role" json:"role"`
	Status       string    `db:"status" json:"-"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

// LoginActivity represents user login activity tracking
type LoginActivity struct {
	ID        string    `db:"id" json:"id"`
	UserID    string    `db:"user_id" json:"user_id"`
	UserAgent string    `db:"user_agent" json:"user_agent"`
	IP        string    `db:"ip" json:"ip"`
	Timestamp time.Time `db:"login_timestamp" json:"timestamp"` // Fixed: matches database column name
}

// ============================================================================
// AUTH VIEW MODELS
// ============================================================================

// UserView represents user data for API responses
type UserView struct {
	ID        string     `json:"id"`
	Email     string     `json:"email"`
	Role      string     `json:"role"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	LastLogin *time.Time `json:"last_login,omitempty"`
	IsActive  bool       `json:"is_active"`
}

// LoginActivityView represents login activity for API responses
type LoginActivityView struct {
	ID        string    `json:"id"`
	UserAgent string    `json:"user_agent"`
	IP        string    `json:"ip"`
	Timestamp time.Time `json:"timestamp"`
	Location  string    `json:"location,omitempty"` // Optional: for IP geolocation
}

// ============================================================================
// AUTH REQUEST/RESPONSE MODELS
// ============================================================================

// LoginRequest represents login request payload
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// RegisterRequest represents registration request payload
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
	Role     string `json:"role,omitempty"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	Token        string              `json:"token"`
	User         UserView            `json:"user"`
	LoginHistory []LoginActivityView `json:"login_history,omitempty"`
}

// RefreshTokenRequest represents token refresh request
type RefreshTokenRequest struct {
	Token string `json:"token" validate:"required"`
}

// ChangePasswordRequest represents password change request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6"`
}
