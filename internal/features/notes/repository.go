package notes

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"simple-notes/internal/domain/notes"
	"simple-notes/internal/shared/errs"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(p *pgxpool.Pool) *Repository {
	return &Repository{pool: p}
}

func (r *Repository) Create(n *notes.Note) error {
	_, err := r.pool.Exec(context.Background(), `
		INSERT INTO notes (user_id, title, content) VALUES ($1, $2, $3)
	`, n.UserID, n.Title, n.Content)
	return err
}

func (r *Repository) ListByUser(userId string) ([]*notes.Note, error) {
	rows, err := r.pool.Query(context.Background(), `
		SELECT id, user_id, title, content, created_at, updated_at 
		FROM notes WHERE user_id = $1 ORDER BY created_at DESC
	`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var noteList []*notes.Note
	for rows.Next() {
		note := &notes.Note{}
		if err := rows.Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, err
		}
		noteList = append(noteList, note)
	}
	return noteList, nil
}

func (r *Repository) FindByID(id string) (*notes.Note, error) {
	note := &notes.Note{}
	err := r.pool.QueryRow(context.Background(), `
		SELECT id, user_id, title, content, created_at, updated_at 
		FROM notes WHERE id = $1
	`, id).Scan(&note.ID, &note.UserID, &note.Title, &note.Content, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return nil, errs.ErrNotFound
	}
	return note, nil
}

func (r *Repository) Update(n *notes.Note) error {
	_, err := r.pool.Exec(context.Background(), `
		UPDATE notes SET title = $1, content = $2, updated_at = NOW() 
		WHERE id = $3
	`, n.Title, n.Content, n.ID)
	return err
}

func (r *Repository) Delete(id string) error {
	_, err := r.pool.Exec(context.Background(), `
		DELETE FROM notes WHERE id = $1
	`, id)
	return err
}
