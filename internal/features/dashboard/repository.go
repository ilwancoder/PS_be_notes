package dashboard

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"runtime"
	"time"

	"simple-notes/internal/domain/dashboard"

	"github.com/jackc/pgx/v5/pgxpool"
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
		WHERE login_timestamp > NOW() - INTERVAL '30 days'
	`
	err = r.pool.QueryRow(context.Background(), query).Scan(&stats.ActiveUsers)
	if err != nil {
		stats.ActiveUsers = 0 // If no login_activities table exists yet
	}

	// Get users registered today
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

	// Get new users this month
	err = r.pool.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM users WHERE created_at > DATE_TRUNC('month', NOW())").Scan(&stats.NewUsers)
	if err != nil {
		return nil, err
	}

	// Get average notes per user
	avgNotes, err := r.GetAverageNotesPerUser()
	if err != nil {
		avgNotes = 0
	}
	stats.AverageNotesPerUser = avgNotes

	return stats, nil
}

// GetUserAnalytics retrieves user analytics data
func (r *Repository) GetUserAnalytics() (*dashboard.UserAnalytics, error) {
	analytics := &dashboard.UserAnalytics{}

	// Registration trends (last 7 days)
	trendsQuery := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as count
		FROM users 
		WHERE created_at > NOW() - INTERVAL '7 days'
		GROUP BY DATE(created_at)
		ORDER BY date
	`

	rows, err := r.pool.Query(context.Background(), trendsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []dashboard.RegistrationTrend
	for rows.Next() {
		var trend dashboard.RegistrationTrend
		var date time.Time
		if err := rows.Scan(&date, &trend.Count); err != nil {
			return nil, err
		}
		trend.Date = date.Format("2006-01-02")
		trends = append(trends, trend)
	}
	analytics.RegistrationTrends = trends

	// Role distribution
	roleDistribution := make(map[string]int)
	roleQuery := "SELECT role, COUNT(*) FROM users GROUP BY role"

	rows, err = r.pool.Query(context.Background(), roleQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var role string
		var count int
		if err := rows.Scan(&role, &count); err != nil {
			return nil, err
		}
		roleDistribution[role] = count
	}

	// Activity patterns
	var daily, weekly, monthly int

	// Daily active users
	err = r.pool.QueryRow(context.Background(), `
		SELECT COUNT(DISTINCT user_id) 
		FROM login_activities 
		WHERE login_timestamp > NOW() - INTERVAL '1 day'
	`).Scan(&daily)
	if err != nil {
		daily = 0
	}

	// Weekly active users
	err = r.pool.QueryRow(context.Background(), `
		SELECT COUNT(DISTINCT user_id) 
		FROM login_activities 
		WHERE login_timestamp > NOW() - INTERVAL '7 days'
	`).Scan(&weekly)
	if err != nil {
		weekly = 0
	}

	// Monthly active users
	err = r.pool.QueryRow(context.Background(), `
		SELECT COUNT(DISTINCT user_id) 
		FROM login_activities 
		WHERE login_timestamp > NOW() - INTERVAL '30 days'
	`).Scan(&monthly)
	if err != nil {
		monthly = 0
	}

	analytics.Demographics = dashboard.Demographics{
		RoleDistribution: roleDistribution,
		ActivityPatterns: dashboard.ActivityPattern{
			Daily:   daily,
			Weekly:  weekly,
			Monthly: monthly,
		},
	}

	return analytics, nil
}

// GetNotesAnalytics retrieves notes analytics data with real aggregates
func (r *Repository) GetNotesAnalytics() (*dashboard.NotesAnalytics, error) {
	analytics := &dashboard.NotesAnalytics{}

	// Creation trends (last 7 days)
	trendsQuery := `
		SELECT 
			DATE(created_at) as date,
			COUNT(*) as count
		FROM notes 
		WHERE created_at > NOW() - INTERVAL '7 days'
		GROUP BY DATE(created_at)
		ORDER BY date
	`

	rows, err := r.pool.Query(context.Background(), trendsQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []dashboard.CreationTrend
	for rows.Next() {
		var trend dashboard.CreationTrend
		var date time.Time
		if err := rows.Scan(&date, &trend.Count); err != nil {
			return nil, err
		}
		trend.Date = date.Format("2006-01-02")
		trends = append(trends, trend)
	}
	analytics.CreationTrends = trends

	// Average note length
	var avgLength sql.NullFloat64
	err = r.pool.QueryRow(context.Background(),
		"SELECT AVG(LENGTH(content)) FROM notes").Scan(&avgLength)
	if err != nil || !avgLength.Valid {
		avgLength.Float64 = 0
	}

	// Most active hours (real, last 30 days)
	hoursQuery := `
		SELECT EXTRACT(HOUR FROM created_at)::int as hour, COUNT(*) as cnt
		FROM notes
		WHERE created_at > NOW() - INTERVAL '30 days'
		GROUP BY hour
		ORDER BY cnt DESC
		LIMIT 6
	`
	hRows, err := r.pool.Query(context.Background(), hoursQuery)
	if err != nil {
		return nil, err
	}
	defer hRows.Close()

	mostActiveHours := make([]int, 0, 6)
	for hRows.Next() {
		var hour, cnt int
		if err := hRows.Scan(&hour, &cnt); err != nil {
			return nil, err
		}
		mostActiveHours = append(mostActiveHours, hour)
	}

	analytics.ActivityPatterns = dashboard.NotesActivityPattern{
		AverageLength:   int(math.Round(avgLength.Float64)),
		MostActiveHours: mostActiveHours,
	}

	return analytics, nil
}

// GetSystemHealth retrieves system health information
func (r *Repository) GetSystemHealth() (*dashboard.SystemHealth, error) {
	health := &dashboard.SystemHealth{}

	// Database health
	dbStatus := "healthy"
	responseTime := "2ms"

	// Test database connection
	start := time.Now()
	err := r.pool.Ping(context.Background())
	if err != nil {
		dbStatus = "unhealthy"
		responseTime = "timeout"
	} else {
		responseTime = fmt.Sprintf("%dms", time.Since(start).Milliseconds())
	}

	// Connection pool stats
	stats := r.pool.Stat()

	health.Database = dashboard.DatabaseHealth{
		Status: dbStatus,
		ConnectionPool: dashboard.ConnectionPool{
			Active: int(stats.AcquiredConns()),
			Idle:   int(stats.IdleConns()),
			Max:    int(stats.MaxConns()),
		},
		ResponseTime: responseTime,
	}

	// System metrics (populated in service with real runtime/db info)
	health.System = dashboard.SystemMetrics{}

	// API metrics (populated in service from in-memory hooks)
	health.API = dashboard.APIMetrics{}

	return health, nil
}

// Real process memory usage from Go runtime; returns humanized string
func (r *Repository) GetProcessMemoryUsage() string {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	// Use HeapAlloc as representative
	return humanizeBytes(ms.HeapAlloc)
}

// CPU usage not available without external agent or cgo; return explicit unsupported
func (r *Repository) GetProcessCPUUsage() string {
	return "unsupported"
}

// Real database size via Postgres
func (r *Repository) GetDatabaseSizeHuman() string {
	var bytes sql.NullInt64
	_ = r.pool.QueryRow(context.Background(), "SELECT pg_database_size(current_database())").Scan(&bytes)
	if !bytes.Valid {
		return "unknown"
	}
	return humanizeBytes(uint64(bytes.Int64))
}

// GetRecentActivities retrieves recent system activities
func (r *Repository) GetRecentActivities(page, limit int) (*dashboard.RecentActivities, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	offset := (page - 1) * limit

	// total
	var total int
	err := r.pool.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM login_activities").Scan(&total)
	if err != nil {
		total = 0
	}

	// activities
	query := `
		SELECT 
			la.id,
			'user_login' as type,
			la.user_id,
			u.email,
			la.login_timestamp,
			la.ip,
			la.user_agent
		FROM login_activities la
		JOIN users u ON la.user_id = u.id
		ORDER BY la.login_timestamp DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(context.Background(), query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []dashboard.ActivityDetail
	for rows.Next() {
		var activity dashboard.ActivityDetail
		var ip, userAgent string

		err := rows.Scan(
			&activity.ID,
			&activity.Type,
			&activity.UserID,
			&activity.UserEmail,
			&activity.Timestamp,
			&ip,
			&userAgent,
		)
		if err != nil {
			return nil, err
		}

		activity.Details = map[string]interface{}{
			"ip":        ip,
			"userAgent": userAgent,
		}

		activities = append(activities, activity)
	}

	result := &dashboard.RecentActivities{
		Activities: activities,
		Pagination: dashboard.Pagination{
			Total:   total,
			Page:    page,
			Limit:   limit,
			HasNext: offset+limit < total,
		},
	}

	return result, nil
}

// GetDashboardConfig retrieves dashboard configuration
func (r *Repository) GetDashboardConfig(userID string) (*dashboard.Config, error) {
	config := &dashboard.Config{}
	query := `
		SELECT id, user_id, theme, refresh_interval, widgets, layout, created_at, updated_at
		FROM dashboard_configs 
		WHERE user_id = $1
	`

	var widgetsJSON []byte
	err := r.pool.QueryRow(context.Background(), query, userID).Scan(
		&config.ID, &config.UserID, &config.Theme, &config.RefreshInterval,
		&widgetsJSON, &config.Layout, &config.CreatedAt, &config.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Return default config (real default; bukan dummy statistik)
		return &dashboard.Config{
			UserID:          userID,
			Theme:           "light",
			RefreshInterval: 30,
			Widgets:         []string{"statistics", "user-analytics", "notes-analytics", "system-health"},
			Layout:          "grid",
		}, nil
	}

	if err != nil {
		return nil, err
	}

	// Parse widgets JSON
	if err := json.Unmarshal(widgetsJSON, &config.Widgets); err != nil {
		return nil, err
	}

	return config, nil
}

// UpdateDashboardConfig updates dashboard configuration
func (r *Repository) UpdateDashboardConfig(config *dashboard.Config) error {
	widgetsJSON, err := json.Marshal(config.Widgets)
	if err != nil {
		return err
	}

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
		widgetsJSON, config.Layout,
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

func humanizeBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
