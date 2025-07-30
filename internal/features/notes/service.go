package notes

import (
	notesdomain "simple-notes/internal/domain/notes"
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

func (s *Service) Create(userId, title, content string) (*notesdomain.Note, error) {
	note := &notesdomain.Note{UserID: userId, Title: title, Content: content}
	if err := s.repo.Create(note); err != nil {
		s.logger.Error("Failed to create note", zap.Error(err))
		return nil, errs.ErrInternal
	}
	return note, nil
}

func (s *Service) List(userId string) ([]*notesdomain.Note, error) {
	return s.repo.ListByUser(userId)
}

func (s *Service) Get(id, userId string) (*notesdomain.Note, error) {
	note, err := s.repo.FindByID(id)
	if err != nil || note.UserID != userId {
		return nil, errs.ErrNotFound
	}
	return note, nil
}

func (s *Service) Update(id, userId, title, content string) error {
	note, err := s.Get(id, userId)
	if err != nil {
		return err
	}
	note.Title = title
	note.Content = content
	return s.repo.Update(note)
}

func (s *Service) Delete(id, userId string) error {
	_, err := s.Get(id, userId)
	if err != nil {
		return err
	}
	return s.repo.Delete(id)
}
