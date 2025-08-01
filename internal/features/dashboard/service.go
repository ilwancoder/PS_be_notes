package dashboard

import (
	"fmt"
	"sync"
	"time"

	"simple-notes/internal/domain/dashboard"
)

type Service struct {
	repo *Repository

	// runtime/system metrics (real, from process)
	startTime time.Time

	// in-memory API metrics (real, from middleware hooks)
	mu                 sync.RWMutex
	reqCountWindow     int
	errCountWindow     int
	totalLatencyWindow time.Duration
	windowStart        time.Time
}

func NewService(r *Repository) *Service {
	return &Service{
		repo:        r,
		startTime:   time.Now(),
		windowStart: time.Now(),
	}
}

// Hook to be called by request metrics middleware
func (s *Service) RecordRequest(duration time.Duration, isError bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// rotate window every 60s
	if time.Since(s.windowStart) >= time.Minute {
		s.reqCountWindow = 0
		s.errCountWindow = 0
		s.totalLatencyWindow = 0
		s.windowStart = time.Now()
	}
	s.reqCountWindow++
	s.totalLatencyWindow += duration
	if isError {
		s.errCountWindow++
	}
}

// GetStatistics retrieves dashboard statistics
func (s *Service) GetStatistics() (*dashboard.Statistics, error) {
	return s.repo.GetStatistics()
}

// GetUserAnalytics retrieves user analytics
func (s *Service) GetUserAnalytics() (*dashboard.UserAnalytics, error) {
	return s.repo.GetUserAnalytics()
}

// GetNotesAnalytics retrieves notes analytics with real data
func (s *Service) GetNotesAnalytics() (*dashboard.NotesAnalytics, error) {
	return s.repo.GetNotesAnalytics()
}

// GetSystemHealth retrieves system health using real runtime/db metrics
func (s *Service) GetSystemHealth() (*dashboard.SystemHealth, error) {
	sys, err := s.repo.GetSystemHealth()
	if err != nil {
		return nil, err
	}

	// Real uptime from process
	uptime := time.Since(s.startTime).Round(time.Second)

	// Real process/db metrics from repository helpers
	memUsage := s.repo.GetProcessMemoryUsage() // from runtime
	cpuUsage := s.repo.GetProcessCPUUsage()     // unsupported if not available
	dbSize := s.repo.GetDatabaseSizeHuman()     // from DB

	sys.System.Uptime = uptime.String()
	sys.System.MemoryUsage = memUsage
	sys.System.CPUUsage = cpuUsage
	sys.System.DiskUsage = dbSize

	// API metrics from in-memory window
	s.mu.RLock()
	req := s.reqCountWindow
	errCount := s.errCountWindow
	avg := time.Duration(0)
	if req > 0 {
		avg = s.totalLatencyWindow / time.Duration(req)
	}
	s.mu.RUnlock()

	sys.API.RequestsPerMinute = req
	sys.API.AverageResponseTime = avg.Round(time.Millisecond).String()
	if req > 0 {
		percent := float64(errCount) / float64(req) * 100
		sys.API.ErrorRate = formatPercent(percent)
	} else {
		sys.API.ErrorRate = "0%"
	}

	return sys, nil
}

// GetRecentActivities retrieves recent activities with pagination
func (s *Service) GetRecentActivities(page, limit int) (*dashboard.RecentActivities, error) {
	return s.repo.GetRecentActivities(page, limit)
}

// GetDashboardConfig retrieves dashboard configuration
func (s *Service) GetDashboardConfig(userID string) (*dashboard.Config, error) {
	return s.repo.GetDashboardConfig(userID)
}

// UpdateDashboardConfig updates dashboard configuration
func (s *Service) UpdateDashboardConfig(config *dashboard.Config) error {
	return s.repo.UpdateDashboardConfig(config)
}

func formatPercent(p float64) string {
	return fmt.Sprintf("%.2f%%", p)
}
