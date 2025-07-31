package dashboard

import (
	"simple-notes/internal/domain/auth"
	"time"
)

// ============================================================================
// DASHBOARD DATABASE MODELS
// ============================================================================

// Activity represents system activity
type Activity struct {
	ID          string                 `json:"id" db:"id"`
	Type        string                 `json:"type" db:"type"`
	Description string                 `json:"description" db:"description"`
	UserID      *string                `json:"userId" db:"user_id"`
	UserName    *string                `json:"userName" db:"user_name"`
	Timestamp   time.Time              `json:"timestamp" db:"timestamp"`
	Details     map[string]interface{} `json:"details"`
}

// Config represents dashboard configuration
type Config struct {
	ID              string    `json:"id" db:"id"`
	UserID          string    `json:"userId" db:"user_id"`
	Theme           string    `json:"theme" db:"theme"`
	RefreshInterval int       `json:"refreshInterval" db:"refresh_interval"`
	Widgets         []string  `json:"widgets" db:"widgets"`
	Layout          string    `json:"layout" db:"layout"`
	CreatedAt       time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
}

// ============================================================================
// DASHBOARD VIEW MODELS
// ============================================================================

// Statistics represents the main dashboard statistics
type Statistics struct {
	TotalUsers  int `json:"totalUsers"`
	TotalNotes  int `json:"totalNotes"`
	ActiveUsers int `json:"activeUsers"`
	NewUsers    int `json:"newUsers"`
	NotesToday  int `json:"notesToday"`
	UsersToday  int `json:"usersToday"`
}

// SystemHealth represents system health status
type SystemHealth struct {
	Status         string `json:"status"`
	DatabaseStatus string `json:"databaseStatus"`
	Uptime         string `json:"uptime"`
	MemoryUsage    int    `json:"memoryUsage"`
	CPUUsage       int    `json:"cpuUsage"`
}

// MetricValue represents a metric with change tracking
type MetricValue struct {
	Value         int64   `json:"value"`
	Change        float64 `json:"change"`
	ChangeType    string  `json:"changeType"` // "increase", "decrease", "stable"
	PreviousValue int64   `json:"previousValue"`
}

// ============================================================================
// ANALYTICS MODELS
// ============================================================================

// UserAnalytics represents comprehensive user analytics data
type UserAnalytics struct {
	Summary      AnalyticsSummary   `json:"summary"`
	TimeSeries   []TimeSeriesData   `json:"timeSeries"`
	Demographics UserDemographics   `json:"demographics"`
}

// AnalyticsSummary represents summary analytics data
type AnalyticsSummary struct {
	TotalUsers       int64   `json:"totalUsers"`
	NewRegistrations int64   `json:"newRegistrations"`
	ActiveUsers      int64   `json:"activeUsers"`
	RetentionRate    float64 `json:"retentionRate"`
}

// TimeSeriesData represents time-based analytics data
type TimeSeriesData struct {
	Date          string `json:"date"`
	Registrations int64  `json:"registrations"`
	Logins        int64  `json:"logins"`
	ActiveUsers   int64  `json:"activeUsers"`
}

// UserDemographics represents user demographic breakdown
type UserDemographics struct {
	ByRole   map[string]int64 `json:"byRole"`
	ByStatus map[string]int64 `json:"byStatus"`
}

// UserAnalytic represents daily user analytics (simplified version)
type UserAnalytic struct {
	Date          string `json:"date"`
	Registrations int    `json:"registrations"`
	Logins        int    `json:"logins"`
	ActiveUsers   int    `json:"activeUsers"`
}

// NotesAnalytic represents daily notes analytics
type NotesAnalytic struct {
	Date         string `json:"date"`
	NotesCreated int    `json:"notesCreated"`
	NotesUpdated int    `json:"notesUpdated"`
	NotesDeleted int    `json:"notesDeleted"`
}

// ============================================================================
// API RESPONSE MODELS
// ============================================================================

// DashboardView represents complete dashboard data for API responses
type DashboardView struct {
	Statistics   Statistics   `json:"statistics"`
	SystemHealth SystemHealth `json:"systemHealth"`
	Activities   []Activity   `json:"activities"`
	Config       *Config      `json:"config,omitempty"`
}

// ActivityView represents activity data for API responses
type ActivityView struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Description string                 `json:"description"`
	User        *auth.UserView         `json:"user,omitempty"`
	Timestamp   time.Time              `json:"timestamp"`
	Details     map[string]interface{} `json:"details"`
	Severity    string                 `json:"severity"`
}

// ConfigView represents dashboard config for API responses
type ConfigView struct {
	ID              string    `json:"id"`
	Theme           string    `json:"theme"`
	RefreshInterval int       `json:"refreshInterval"`
	Widgets         []string  `json:"widgets"`
	Layout          string    `json:"layout"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
