package user

import (
	"time"
)

// UserWithStats represents a user with additional statistics
type UserWithStats struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	NotesCount int        `json:"notes_count"`
	LastLogin  *time.Time `json:"last_login,omitempty"`
}

// PaginationInfo represents pagination metadata
type PaginationInfo struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// UserListResponse represents the response for user list with stats
type UserListResponse struct {
	Users      []UserWithStats `json:"users"`
	Pagination PaginationInfo  `json:"pagination"`
}
