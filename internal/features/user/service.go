package user

import (
	"simple-notes/internal/domain/auth"
	"simple-notes/internal/shared/errs"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo   *Repository
	logger *zap.Logger
}

func NewService(r *Repository, l *zap.Logger) *Service {
	return &Service{repo: r, logger: l}
}

// CreateUser - Admin creates user with specified role
func (s *Service) CreateUser(email, password, role string) (*auth.User, error) {
	// Check if user already exists
	if _, err := s.repo.GetByEmail(email); err == nil {
		return nil, errs.ErrUserExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, errs.ErrInternal
	}

	// Create user
	user := &auth.User{
		Email:        email,
		PasswordHash: string(hashedPassword),
		Role:         role,
	}

	if err := s.repo.Create(user); err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, errs.ErrInternal
	}

	// Remove password from response
	user.PasswordHash = ""
	return user, nil
}

// ListUsers - Admin lists all users with pagination
func (s *Service) ListUsers(page, limit int) ([]*auth.User, int, error) {
	offset := (page - 1) * limit

	users, err := s.repo.ListAll(limit, offset)
	if err != nil {
		s.logger.Error("Failed to list users", zap.Error(err))
		return nil, 0, errs.ErrInternal
	}

	total, err := s.repo.CountUsers()
	if err != nil {
		s.logger.Error("Failed to count users", zap.Error(err))
		return nil, 0, errs.ErrInternal
	}

	return users, total, nil
}

// ListUsersWithStats - Admin lists all users with statistics
func (s *Service) ListUsersWithStats(page, limit int) (*UserListResponse, error) {
	offset := (page - 1) * limit

	s.logger.Info("Service: ListUsersWithStats called", 
		zap.Int("page", page), 
		zap.Int("limit", limit), 
		zap.Int("offset", offset))

	users, err := s.repo.ListAllWithStats(limit, offset)
	if err != nil {
		s.logger.Error("Failed to list users with stats", zap.Error(err))
		return nil, errs.ErrInternal
	}

	s.logger.Info("Service: Users retrieved from repository", 
		zap.Int("userCount", len(users)))

	total, err := s.repo.CountUsers()
	if err != nil {
		s.logger.Error("Failed to count users", zap.Error(err))
		return nil, errs.ErrInternal
	}

	s.logger.Info("Service: Total users counted", 
		zap.Int("total", total))

	response := &UserListResponse{
		Users: users,
		Pagination: PaginationInfo{
			Page:  page,
			Limit: limit,
			Total: total,
		},
	}

	return response, nil
}

// GetUser - Admin gets user by ID
func (s *Service) GetUser(userID string) (*UserWithStats, error) {
	user, err := s.repo.GetByIDWithStats(userID)
	if err != nil {
		s.logger.Error("Failed to get user by ID", zap.String("userID", userID), zap.Error(err))
		return nil, errs.ErrNotFound
	}
	return user, nil
}

// UpdateUser - Admin updates user information
func (s *Service) UpdateUser(userID string, email, password, role *string) (*auth.User, error) {
	// Get existing user
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	// Update fields if provided
	if email != nil {
		// Check if email is already taken by another user
		if existingUser, err := s.repo.GetByEmail(*email); err == nil && existingUser.ID != userID {
			return nil, errs.ErrUserExists
		}
		user.Email = *email
	}

	if password != nil {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(*password), bcrypt.DefaultCost)
		if err != nil {
			s.logger.Error("Failed to hash password", zap.Error(err))
			return nil, errs.ErrInternal
		}
		user.PasswordHash = string(hashedPassword)
	}

	if role != nil {
		user.Role = *role
	}

	if err := s.repo.Update(user); err != nil {
		s.logger.Error("Failed to update user", zap.Error(err))
		return nil, errs.ErrInternal
	}

	// Remove password from response
	user.PasswordHash = ""
	return user, nil
}

// DeleteUser - Admin deletes user
func (s *Service) DeleteUser(userID string) error {
	// Check if user exists
	if _, err := s.repo.GetByID(userID); err != nil {
		return errs.ErrNotFound
	}

	if err := s.repo.Delete(userID); err != nil {
		s.logger.Error("Failed to delete user", zap.Error(err))
		return errs.ErrInternal
	}

	return nil
}

// ChangeUserRole - Admin changes user role
func (s *Service) ChangeUserRole(userID, role string) (*auth.User, error) {
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, errs.ErrNotFound
	}

	user.Role = role
	updatedAt, err := s.repo.UpdateRole(userID, role)
	if err != nil {
		s.logger.Error("Failed to update user role", zap.Error(err))
		return nil, errs.ErrInternal
	}

	user.UpdatedAt = updatedAt

	// Remove password from response
	user.PasswordHash = ""
	return user, nil
}
