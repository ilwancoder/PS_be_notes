package notes

import (
	"simple-notes/internal/domain/notes"
	"simple-notes/internal/shared/errs"

	"go.uber.org/zap"
)

type Service struct {
	repo   *Repository
	logger *zap.Logger
}

func NewService(r *Repository, l *zap.Logger) *Service {
	return &Service{repo: r, logger: l}
}

func (s *Service) Create(userId, title, content string) (*notes.Note, error) {
	note := &notes.Note{
		UserID:  userId,
		Title:   title,
		Content: content,
	}

	if err := s.repo.Create(note); err != nil {
		s.logger.Error("Failed to create note", zap.Error(err))
		return nil, errs.ErrInternal
	}

	return note, nil
}

func (s *Service) List(userId string) ([]*notes.Note, error) {
	notes, err := s.repo.ListByUser(userId)
	if err != nil {
		s.logger.Error("Failed to list notes", zap.Error(err))
		return nil, errs.ErrInternal
	}
	return notes, nil
}

func (s *Service) Get(id, userId string) (*notes.Note, error) {
	note, err := s.repo.GetByID(id)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	if note.UserID != userId {
		return nil, errs.ErrForbidden
	}

	return note, nil
}

func (s *Service) Update(id, userId, title, content string) error {
	note, err := s.repo.GetByID(id)
	if err != nil {
		return errs.ErrNotFound
	}

	if note.UserID != userId {
		return errs.ErrForbidden
	}

	// Update note fields
	note.Title = title
	note.Content = content

	if err := s.repo.Update(note); err != nil {
		s.logger.Error("Failed to update note", zap.Error(err))
		return errs.ErrInternal
	}

	return nil
}

func (s *Service) Delete(id, userId string) error {
	note, err := s.repo.GetByID(id)
	if err != nil {
		return errs.ErrNotFound
	}

	if note.UserID != userId {
		return errs.ErrForbidden
	}

	if err := s.repo.Delete(id); err != nil {
		s.logger.Error("Failed to delete note", zap.Error(err))
		return errs.ErrInternal
	}

	return nil
}

// ListNotesByUser - Admin service to list notes by specific user
func (s *Service) ListNotesByUser(userId string) ([]*notes.Note, error) {
	notes, err := s.repo.ListByUser(userId)
	if err != nil {
		s.logger.Error("Failed to list notes by user", zap.Error(err))
		return nil, errs.ErrInternal
	}
	return notes, nil
}
