package dashboard

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"simple-notes/internal/domain/dashboard"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(p *pgxpool.Pool) *Repository {
	return &Repository{pool: p}
}

// GetStatistics retrieves main dashboard statistics
func (r *Repository) GetStatistics() (*dashboard.Statistics, error) {
	stats := &dashboard.Statistics{}
	
	// Get total users
	err := r.pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM users").Scan(&stats.TotalUsers)
	if err != nil {
		return nil, err
	}

	// Get total notes
	err = r.pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM notes").Scan(&stats.TotalNotes)
	if err != nil {
		return nil, err
	}

	// Get active users (logged in within last 30 days)
	query := `
		SELECT COUNT(DISTINCT user_id) 
		FROM login_activities 
		WHERE timestamp > NOW() - INTERVAL '30 days'
	`
	err = r.pool.QueryRow(context.Background(), query).Scan(&stats.ActiveUsers)
	if err != nil {
		stats.ActiveUsers = 0 // If no login_activities table exists yet
	}

	// Get new users (registered today)
	err = r.pool.QueryRow(context.Background(), 
		"SELECT COUNT(*) FROM users WHERE DATE(created_at) = CURRENT_DATE").Scan(&stats.UsersToday)
	if err != nil {
		return nil, err
	}

	// Get notes created today
	err = r.pool.QueryRow(context.Background(), 
		"SELECT COUNT(*) FROM notes WHERE DATE(created_at) = CURRENT_DATE").Scan(&stats.NotesToday)
	if err != nil {
		return nil, err
	}

	// Get new users this week
	err = r.pool.QueryRow(context.Background(), 
		"SELECT COUNT(*) FROM users WHERE created_at > NOW() - INTERVAL '7 days'").Scan(&stats.NewUsers)
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// GetUserAnalytics retrieves user analytics data
func (r *Repository) GetUserAnalytics() (*dashboard.UserAnalytics, error) {
	analytics := &dashboard.UserAnalytics{}

	// Get summary data
	summary := dashboard.AnalyticsSummary{}
	
	// Total users
	err := r.pool.QueryRow(context.Background(), "SELECT COUNT(*) FROM users").Scan(&summary.TotalUsers)
	if err != nil {
		return nil, err
	}

	// New registrations this month
	err = r.pool.QueryRow(context.Background(), 
		"SELECT COUNT(*) FROM users WHERE created_at > DATE_TRUNC('month', NOW())").Scan(&summary.NewRegistrations)
	if err != nil {
		return nil, err
	}

	// Active users (last 30 days)
	query := `
		SELECT COUNT(DISTINCT user_id) 
		FROM login_activities 
		WHERE timestamp > NOW() - INTERVAL '30 days'
	`
	err = r.pool.QueryRow(context.Background(), query).Scan(&summary.ActiveUsers)
	if err != nil {
		summary.ActiveUsers = 0
	}

	// Calculate retention rate (simplified)
	if summary.TotalUsers > 0 {
		summary.RetentionRate = float64(summary.ActiveUsers) / float64(summary.TotalUsers) * 100
	}

	analytics.Summary = summary

	// Get demographics by role
	demographics := dashboard.UserDemographics{
		ByRole:   make(map[string]int64),
		ByStatus: make(map[string]int64),
	}

	// Role demographics
	rows, err := r.pool.Query(context.Background(), "SELECT role, COUNT(*) FROM users GROUP BY role")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var role string
		var count int64
		if err := rows.Scan(&role, &count); err != nil {
			return nil, err
		}
		demographics.ByRole[role] = count
	}

	// Status demographics (active/inactive based on recent login)
	activeCount := int64(0)
	inactiveCount := int64(0)

	err = r.pool.QueryRow(context.Background(), `
		SELECT COUNT(DISTINCT u.id) 
		FROM users u 
		LEFT JOIN login_activities la ON u.id = la.user_id 
		WHERE la.timestamp > NOW() - INTERVAL '30 days'
	`).Scan(&activeCount)
	if err != nil {
		activeCount = 0
	}

	inactiveCount = summary.TotalUsers - activeCount
	demographics.ByStatus["active"] = activeCount
	demographics.ByStatus["inactive"] = inactiveCount

	analytics.Demographics = demographics

	// Get time series data (last 7 days)
	timeSeries := []dashboard.TimeSeriesData{}
	timeQuery := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as registrations
		FROM users 
		WHERE created_at > NOW() - INTERVAL '7 days'
		GROUP BY DATE(created_at)
		ORDER BY date
	`

	rows, err = r.pool.Query(context.Background(), timeQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var ts dashboard.TimeSeriesData
		var date time.Time
		if err := rows.Scan(&date, &ts.Registrations); err != nil {
			return nil, err
		}
		ts.Date = date.Format("2006-01-02")
		ts.Logins = 0 // Can be populated from login_activities if needed
		ts.ActiveUsers = 0 // Can be calculated if needed
		timeSeries = append(timeSeries, ts)
	}

	analytics.TimeSeries = timeSeries

	return analytics, nil
}

// GetNotesAnalytics retrieves notes analytics data
func (r *Repository) GetNotesAnalytics() ([]dashboard.NotesAnalytic, error) {
	query := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as notes_created
		FROM notes 
		WHERE created_at > NOW() - INTERVAL '7 days'
		GROUP BY DATE(created_at)
		ORDER BY date
	`

	rows, err := r.pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analytics []dashboard.NotesAnalytic
	for rows.Next() {
		var analytic dashboard.NotesAnalytic
		var date time.Time
		if err := rows.Scan(&date, &analytic.NotesCreated); err != nil {
			return nil, err
		}
		analytic.Date = date.Format("2006-01-02")
		analytic.NotesUpdated = 0 // Can be tracked if update timestamps are stored
		analytic.NotesDeleted = 0 // Can be tracked if deletion logs are kept
		analytics = append(analytics, analytic)
	}

	return analytics, nil
}

// GetSystemHealth retrieves system health information
func (r *Repository) GetSystemHealth() (*dashboard.SystemHealth, error) {
	health := &dashboard.SystemHealth{
		Status:         "healthy",
		DatabaseStatus: "connected",
		Uptime:         "24h", // This would be calculated from app start time
		MemoryUsage:    45,    // This would be from runtime.MemStats
		CPUUsage:       25,    // This would be from system monitoring
	}

	// Test database connection
	err := r.pool.Ping(context.Background())
	if err != nil {
		health.DatabaseStatus = "disconnected"
		health.Status = "unhealthy"
	}

	return health, nil
}

// GetRecentActivities retrieves recent system activities
func (r *Repository) GetRecentActivities(limit int) ([]dashboard.Activity, error) {
	// This is a simplified version - in real implementation you'd have an activities table
	activities := []dashboard.Activity{
		{
			ID:          "1",
			Type:        "user_registration",
			Description: "New user registered",
			Timestamp:   time.Now().Add(-1 * time.Hour),
		},
		{
			ID:          "2",
			Type:        "note_created",
			Description: "Note created",
			Timestamp:   time.Now().Add(-2 * time.Hour),
		},
	}

	return activities, nil
}

// GetDashboardConfig retrieves dashboard configuration
func (r *Repository) GetDashboardConfig(userID string) (*dashboard.Config, error) {
	config := &dashboard.Config{}
	query := `
		SELECT id, user_id, theme, refresh_interval, widgets, layout, created_at, updated_at
		FROM dashboard_configs 
		WHERE user_id = $1
	`
	
	err := r.pool.QueryRow(context.Background(), query, userID).Scan(
		&config.ID, &config.UserID, &config.Theme, &config.RefreshInterval,
		&config.Widgets, &config.Layout, &config.CreatedAt, &config.UpdatedAt,
	)
	
	if err == sql.ErrNoRows {
		// Return default config
		return &dashboard.Config{
			UserID:          userID,
			Theme:           "light",
			RefreshInterval: 30,
			Widgets:         []string{"statistics", "recent_notes", "user_activity"},
			Layout:          "grid",
		}, nil
	}
	
	return config, err
}

// UpdateDashboardConfig updates dashboard configuration
func (r *Repository) UpdateDashboardConfig(config *dashboard.Config) error {
	query := `
		INSERT INTO dashboard_configs (user_id, theme, refresh_interval, widgets, layout, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (user_id) 
		DO UPDATE SET 
			theme = $2,
			refresh_interval = $3,
			widgets = $4,
			layout = $5,
			updated_at = NOW()
		RETURNING id, created_at, updated_at
	`
	
	return r.pool.QueryRow(context.Background(), query,
		config.UserID, config.Theme, config.RefreshInterval,
		config.Widgets, config.Layout,
	).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
}

// GetAverageNotesPerUser calculates average notes per user
func (r *Repository) GetAverageNotesPerUser() (float64, error) {
	var avg sql.NullFloat64
	query := `
		SELECT AVG(note_count) 
		FROM (
			SELECT COUNT(*) as note_count 
			FROM notes 
			GROUP BY user_id
		) user_notes
	`
	
	err := r.pool.QueryRow(context.Background(), query).Scan(&avg)
	if err != nil {
		return 0, err
	}
	
	if !avg.Valid {
		return 0, nil
	}
	
	return avg.Float64, nil
}
