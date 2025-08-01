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

// Register - Public user registration (self-registration)
func (s *Service) Register(email, password string) (*authdomain.User, error) {
	// Check if user already exists
	if _, err := s.repo.FindByEmail(email); err == nil {
		return nil, errs.ErrUserExists
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, errs.ErrInternal
	}

	user := &authdomain.User{
		Email:        email,
		PasswordHash: string(hash),
		Role:         "user", // Default role for self-registration
	}

	if err := s.repo.Create(user); err != nil {
		s.logger.Error("Failed to create user", zap.Error(err))
		return nil, err
	}

	// Remove sensitive data from response
	user.PasswordHash = ""
	return user, nil
}

// Login - User authentication with activity tracking
func (s *Service) Login(email, password, userAgent, ip string) (string, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		s.logger.Warn("Login attempt with invalid email", zap.String("email", email))
		return "", errs.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		s.logger.Warn("Login attempt with invalid password", zap.String("email", email))
		return "", errs.ErrInvalidCredentials
	}

	// Track login activity
	activity := &authdomain.LoginActivity{
		UserID:    user.ID,
		UserAgent: userAgent,
		IP:        ip,
	}
	if err := s.repo.CreateLoginActivity(activity); err != nil {
		s.logger.Error("Failed to create login activity", 
			zap.Error(err),
			zap.String("user_id", user.ID),
			zap.String("ip", ip),
		)
		// Don't fail login if activity tracking fails
	} else {
		s.logger.Info("Login activity tracked successfully", 
			zap.String("user_id", user.ID),
			zap.String("email", email),
			zap.String("ip", ip),
		)
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
		"iat":  time.Now().Unix(),
	})
	
	tokenString, err := token.SignedString([]byte(s.secret))
	if err != nil {
		s.logger.Error("Failed to sign JWT token", zap.Error(err))
		return "", errs.ErrInternal
	}

	s.logger.Info("User logged in successfully", 
		zap.String("user_id", user.ID),
		zap.String("email", email),
	)

	return tokenString, nil
}

// Refresh - Generate new token from valid existing token
func (s *Service) Refresh(token string) (string, error) {
	claims := jwt.MapClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	
	if err != nil || !parsedToken.Valid {
		s.logger.Warn("Invalid token refresh attempt", zap.Error(err))
		return "", errs.ErrInvalidToken
	}

	// Check if token is expired
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			s.logger.Warn("Expired token refresh attempt")
			return "", errs.ErrTokenExpired
		}
	}

	// Generate new token with extended expiry
	newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  claims["sub"],
		"role": claims["role"],
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
		"iat":  time.Now().Unix(),
	})
	
	tokenString, err := newToken.SignedString([]byte(s.secret))
	if err != nil {
		s.logger.Error("Failed to sign refreshed JWT token", zap.Error(err))
		return "", errs.ErrInternal
	}

	s.logger.Info("Token refreshed successfully", zap.String("user_id", claims["sub"].(string)))
	return tokenString, nil
}

// GetUserLoginHistory - Get user's login history
func (s *Service) GetUserLoginHistory(userID string, limit int) ([]*authdomain.LoginActivity, error) {
	if limit <= 0 || limit > 100 {
		limit = 10 // Default limit
	}
	
	activities, err := s.repo.GetUserLoginHistory(userID, limit)
	if err != nil {
		s.logger.Error("Failed to get user login history", 
			zap.Error(err),
			zap.String("user_id", userID),
		)
		return nil, err
	}
	
	return activities, nil
}

// GetLastLoginTime - Get user's last login time
func (s *Service) GetLastLoginTime(userID string) (*authdomain.LoginActivity, error) {
	activity, err := s.repo.GetLastLoginTime(userID)
	if err != nil {
		s.logger.Error("Failed to get last login time", 
			zap.Error(err),
			zap.String("user_id", userID),
		)
		return nil, err
	}
	
	return activity, nil
}
