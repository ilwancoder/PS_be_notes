package auth

import (
	"time"

	authdomain "simple-notes/internal/domain/auth"
	"simple-notes/internal/shared/errs"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo   *Repository
	secret string
	logger *zap.Logger
}

func NewService(r *Repository, secret string, l *zap.Logger) *Service {
	return &Service{repo: r, secret: secret, logger: l}
}

func (s *Service) Register(email, password string) (*authdomain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &authdomain.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user",
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *Service) Login(email, password, userAgent, ip string) (string, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", errs.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", errs.ErrInvalidCredentials
	}

	// Track login activity
	activity := &authdomain.LoginActivity{
		UserID:    user.ID,
		UserAgent: userAgent,
		IP:        ip,
	}
	if err := s.repo.CreateLoginActivity(activity); err != nil {
		s.logger.Error("Failed to create login activity", zap.Error(err))
		return "", err
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString([]byte(s.secret))
}

func (s *Service) Refresh(token string) (string, error) {
	// Parse and validate token, generate new one
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	if err != nil {
		return "", errs.ErrInvalidToken
	}

	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  claims["sub"],
		"role": claims["role"],
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})
	return newToken.SignedString([]byte(s.secret))
}
