package notes

import (
	"simple-notes/internal/domain/auth"
	"simple-notes/internal/domain/common"
	"time"
)

// ============================================================================
// NOTES DATABASE MODELS
// ============================================================================

// Note represents the note entity in database
type Note struct {
	ID        string    `db:"id" json:"id"`
	UserID    string    `db:"user_id" json:"user_id"`
	Title     string    `db:"title" json:"title"`
	Content   string    `db:"content" json:"content"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ============================================================================
// NOTES VIEW MODELS
// ============================================================================

// NoteView represents note data for API responses
type NoteView struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	Content   string         `json:"content"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Author    *auth.UserView `json:"author,omitempty"` // For admin views
	WordCount int            `json:"word_count"`
	Preview   string         `json:"preview"` // First 100 chars
}

// ============================================================================
// NOTES REQUEST/RESPONSE MODELS
// ============================================================================

// CreateNoteRequest represents create note request payload
type CreateNoteRequest struct {
	Title   string `json:"title" validate:"required,max=255"`
	Content string `json:"content" validate:"required"`
}

// UpdateNoteRequest represents update note request payload
type UpdateNoteRequest struct {
	Title   *string `json:"title,omitempty" validate:"omitempty,max=255"`
	Content *string `json:"content,omitempty"`
}

// NotesListResponse represents paginated notes response
type NotesListResponse struct {
	Notes      []NoteView        `json:"notes"`
	Pagination common.Pagination `json:"pagination"`
}
