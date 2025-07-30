package admin

import (
	"simple-notes/internal/domain/auth"
	notesDomain "simple-notes/internal/domain/notes"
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

func (s *Service) ListUsers() ([]*auth.User, error) {
	return s.repo.ListAll()
}

func (s *Service) ListNotesByUser(userId string) ([]*notesDomain.Note, error) {
	notes, err := s.repo.ListNotesByUser(userId)
	if err != nil {
		s.logger.Error("Failed to list notes", zap.Error(err))
		return nil, errs.ErrInternal
	}
	return notes, nil
}
