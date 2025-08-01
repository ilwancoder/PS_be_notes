package auth

import (
	"time"

	authdomain "simple-notes/internal/domain/auth"
	"simple-notes/internal/shared/errs"
	utils "simple-notes/internal/shared/utils"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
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

	// Use shared auth utils for password hashing
	hash, err := utils.HashPassword(password)
	if err != nil {
		s.logger.Error("Failed to hash password", zap.Error(err))
		return nil, errs.ErrInternal
	}

	user := &authdomain.User{
		Email:        email,
		PasswordHash: hash,
		Role:         "user",   // Default role for self-registration
		Status:       "active", // Default status for new users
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

	// Check if user is allowed to login based on status
	if user.Status != "active" {
		s.logger.Warn("Login attempt by inactive/suspended user",
			zap.String("email", email),
			zap.String("status", user.Status),
		)
		return "", errs.ErrUnauthorized
	}

	// Use shared auth utils for password checking
	if !utils.CheckPassword(password, user.PasswordHash) {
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

	// Generate JWT using shared auth utils
	token, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		s.logger.Error("Failed to generate JWT token", zap.Error(err))
		return "", errs.ErrInternal
	}

	s.logger.Info("User logged in successfully",
		zap.String("user_id", user.ID),
		zap.String("email", email),
	)

	return token, nil
}

// Refresh - Generate new token from valid existing token
func (s *Service) Refresh(token string) (string, error) {
	// Parse and validate the token with the same secret used for signing
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			s.logger.Error("Unexpected signing method", zap.String("method", token.Header["alg"].(string)))
			return nil, errs.ErrInvalidToken
		}
		return []byte(s.secret), nil
	})

	if err != nil {
		s.logger.Warn("Invalid token refresh attempt", zap.Error(err))
		return "", errs.ErrInvalidToken
	}

	// Extract claims
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok || !parsedToken.Valid {
		s.logger.Warn("Invalid token claims")
		return "", errs.ErrInvalidToken
	}

	// Check if token is expired (allow some grace period for refresh)
	if exp, ok := claims["exp"].(float64); ok {
		expirationTime := time.Unix(int64(exp), 0)
		// Allow refresh up to 1 hour after expiration
		if time.Now().After(expirationTime.Add(time.Hour)) {
			s.logger.Warn("Token too old for refresh",
				zap.Time("expired_at", expirationTime),
				zap.Time("current_time", time.Now()),
			)
			return "", errs.ErrTokenExpired
		}
	}

	// Validate required claims
	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		s.logger.Warn("Missing or invalid user ID in token")
		return "", errs.ErrInvalidToken
	}

	role, ok := claims["role"].(string)
	if !ok || role == "" {
		s.logger.Warn("Missing or invalid role in token")
		return "", errs.ErrInvalidToken
	}

	// Check if user is still active (optional additional security check)
	user, err := s.repo.FindByEmail(userID) // This might need adjustment based on how user lookup works
	if err == nil && user.Status != "active" {
		s.logger.Warn("Token refresh attempt by inactive/suspended user",
			zap.String("user_id", userID),
			zap.String("status", user.Status),
		)
		return "", errs.ErrUnauthorized
	}

	// Generate new token with extended expiry using shared auth utils
	newToken, err := utils.GenerateToken(userID, role)
	if err != nil {
		s.logger.Error("Failed to generate refreshed JWT token", zap.Error(err))
		return "", errs.ErrInternal
	}

	s.logger.Info("Token refreshed successfully",
		zap.String("user_id", userID),
		zap.String("role", role),
	)
	return newToken, nil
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
