package admin

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"simple-notes/internal/domain/auth"
	"simple-notes/internal/domain/notes"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(p *pgxpool.Pool) *Repository {
	return &Repository{pool: p}
}

func (r *Repository) ListAll() ([]*auth.User, error) {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, email, role, created_at FROM users ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*auth.User
	for rows.Next() {
		user := &auth.User{}
		if err := rows.Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *Repository) ListNotesByUser(userId string) ([]*notes.Note, error) {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, title, content, created_at FROM notes 
		WHERE user_id = $1 ORDER BY created_at DESC
	`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var noteList []*notes.Note
	for rows.Next() {
		note := &notes.Note{}
		if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.CreatedAt); err != nil {
			return nil, err
		}
		noteList = append(noteList, note)
	}
	return noteList, nil
}
