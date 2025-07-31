package user

import (
	"time"
)

// UserWithStats represents user data with additional statistics for admin view
type UserWithStats struct {
	ID         string     `json:"id"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	Status     string     `json:"status"` // "active" or "inactive"
	NotesCount int        `json:"notesCount"`
	LastLogin  *time.Time `json:"lastLogin,omitempty"`
	CreatedAt  time.Time  `json:"createdAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// UserListResponse represents the response for user list with pagination
type UserListResponse struct {
	Users      []UserWithStats `json:"users"`
	Pagination PaginationInfo  `json:"pagination"`
}

// PaginationInfo represents pagination information
type PaginationInfo struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}
