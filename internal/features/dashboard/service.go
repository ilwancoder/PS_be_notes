package dashboard

import (
	"context"
	"simple-notes/internal/domain/dashboard"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetStatistics(ctx context.Context) (*dashboard.Statistics, error) {
	return s.repo.GetDashboardStats(ctx, "24h")
}

func (s *Service) GetUserAnalytics(ctx context.Context, days int) ([]dashboard.UserAnalytic, error) {
	// Get real data from repository
	timeSeries, err := s.repo.getUserAnalyticsTimeSeries(ctx, "30d", "day", []string{"registrations", "logins", "active_users"})
	if err != nil {
		return nil, err
	}

	// Convert to UserAnalytic format
	var analytics []dashboard.UserAnalytic
	for _, data := range timeSeries {
		analytic := dashboard.UserAnalytic{
			Date:          data.Date,
			Registrations: int(data.Registrations),
			Logins:        int(data.Logins),
			ActiveUsers:   int(data.ActiveUsers),
		}
		analytics = append(analytics, analytic)
	}

	return analytics, nil
}

func (s *Service) GetNotesAnalytics(ctx context.Context, days int) ([]dashboard.NotesAnalytic, error) {
	// Get real data from repository
	return s.repo.GetNotesAnalytics(ctx, days)
}

func (s *Service) GetSystemHealth(ctx context.Context) (*dashboard.SystemHealth, error) {
	return s.repo.GetSystemHealth(ctx)
}

func (s *Service) GetRecentActivities(ctx context.Context, limit int) ([]dashboard.Activity, error) {
	activities, _, err := s.repo.GetRecentActivity(ctx, limit, 0, "", nil)
	return activities, err
}

func (s *Service) GetDashboardConfig(ctx context.Context, userID string) (*dashboard.Config, error) {
	return s.repo.GetDashboardConfig(ctx, userID)
}

func (s *Service) UpdateDashboardConfig(ctx context.Context, config *dashboard.Config) error {
	return s.repo.UpdateDashboardConfig(ctx, config.UserID, config)
}
