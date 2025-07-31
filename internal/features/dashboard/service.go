package dashboard

import (
	"simple-notes/internal/domain/dashboard"
)

type Service struct {
	repo *Repository
}

func NewService(r *Repository) *Service {
	return &Service{repo: r}
}

// GetStatistics retrieves dashboard statistics
func (s *Service) GetStatistics() (*dashboard.Statistics, error) {
	stats, err := s.repo.GetStatistics()
	if err != nil {
		return nil, err
	}

	// Add average notes per user
	avgNotes, err := s.repo.GetAverageNotesPerUser()
	if err != nil {
		// Don't fail the whole request if this fails
		avgNotes = 0
	}

	// Add average to statistics - we'll use it in the handler
	// For now, just ensure the variable is used
	_ = avgNotes
	
	return stats, nil
}

// GetUserAnalytics retrieves user analytics
func (s *Service) GetUserAnalytics() (*dashboard.UserAnalytics, error) {
	return s.repo.GetUserAnalytics()
}

// GetNotesAnalytics retrieves notes analytics
func (s *Service) GetNotesAnalytics() ([]dashboard.NotesAnalytic, error) {
	return s.repo.GetNotesAnalytics()
}

// GetSystemHealth retrieves system health
func (s *Service) GetSystemHealth() (*dashboard.SystemHealth, error) {
	return s.repo.GetSystemHealth()
}

// GetRecentActivities retrieves recent activities
func (s *Service) GetRecentActivities() ([]dashboard.Activity, error) {
	return s.repo.GetRecentActivities(10)
}

// GetDashboardConfig retrieves dashboard configuration
func (s *Service) GetDashboardConfig(userID string) (*dashboard.Config, error) {
	return s.repo.GetDashboardConfig(userID)
}

// UpdateDashboardConfig updates dashboard configuration
func (s *Service) UpdateDashboardConfig(config *dashboard.Config) error {
	return s.repo.UpdateDashboardConfig(config)
}

// GetAverageNotesPerUser gets average notes per user
func (s *Service) GetAverageNotesPerUser() (float64, error) {
	return s.repo.GetAverageNotesPerUser()
}
