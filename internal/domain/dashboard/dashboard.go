package dashboard

import "time"

// Statistics represents the main dashboard statistics
type Statistics struct {
	TotalUsers   int `json:"totalUsers"`
	TotalNotes   int `json:"totalNotes"`
	ActiveUsers  int `json:"activeUsers"`
	NewUsers     int `json:"newUsers"`
	NotesToday   int `json:"notesToday"`
	UsersToday   int `json:"usersToday"`
}

// UserAnalytic represents user analytics data point
type UserAnalytic struct {
	Date          string `json:"date" db:"date"`
	Registrations int    `json:"registrations" db:"registrations"`
	Logins        int    `json:"logins" db:"logins"`
	ActiveUsers   int    `json:"activeUsers" db:"active_users"`
}

// NotesAnalytic represents notes analytics data point
type NotesAnalytic struct {
	Date         string `json:"date" db:"date"`
	NotesCreated int    `json:"notesCreated" db:"notes_created"`
	NotesUpdated int    `json:"notesUpdated" db:"notes_updated"`
	NotesDeleted int    `json:"notesDeleted" db:"notes_deleted"`
}

// SystemHealth represents system health status
type SystemHealth struct {
	Status         string `json:"status"`
	DatabaseStatus string `json:"databaseStatus"`
	Uptime         string `json:"uptime"`
	MemoryUsage    int    `json:"memoryUsage"`
	CPUUsage       int    `json:"cpuUsage"`
}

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

// DashboardStats represents the main dashboard statistics (alias for backward compatibility)
type DashboardStats = Statistics

// MetricValue represents a metric with change tracking
type MetricValue struct {
	Value         int64   `json:"value"`
	Change        float64 `json:"change"`
	ChangeType    string  `json:"changeType"`
	PreviousValue int64   `json:"previousValue"`
}

// UptimeValue represents system uptime information
type UptimeValue struct {
	Value         string    `json:"value"`
	UptimeSeconds int64     `json:"uptimeSeconds"`
	LastDowntime  time.Time `json:"lastDowntime"`
}

// RevenueValue represents revenue metrics
type RevenueValue struct {
	Value      float64 `json:"value"`
	Change     float64 `json:"change"`
	ChangeType string  `json:"changeType"`
	Currency   string  `json:"currency"`
}

// ResponseTime represents API response time metrics
type ResponseTime struct {
	Average int    `json:"average"`
	P95     int    `json:"p95"`
	P99     int    `json:"p99"`
	Unit    string `json:"unit"`
}

// DatabaseStatus represents database connection status
type DatabaseStatus struct {
	Status         string         `json:"status"`
	ConnectionPool ConnectionPool `json:"connectionPool"`
	QueryTime      QueryTime      `json:"queryTime"`
}

// ConnectionPool represents database connection pool info
type ConnectionPool struct {
	Active int `json:"active"`
	Idle   int `json:"idle"`
	Total  int `json:"total"`
}

// QueryTime represents database query performance
type QueryTime struct {
	Average int    `json:"average"`
	Unit    string `json:"unit"`
}

// ResourceUsage represents memory usage
type ResourceUsage struct {
	Used      int    `json:"used"`
	Available int    `json:"available"`
	Unit      string `json:"unit"`
	TotalMB   int    `json:"totalMB"`
}

// CPUUsage represents CPU usage metrics
type CPUUsage struct {
	Current int    `json:"current"`
	Average int    `json:"average"`
	Unit    string `json:"unit"`
}

// UptimeInfo represents uptime information
type UptimeInfo struct {
	Seconds   int64  `json:"seconds"`
	Formatted string `json:"formatted"`
}

// ServiceStatus represents individual service status
type ServiceStatus struct {
	Name         string `json:"name"`
	Status       string `json:"status"`
	ResponseTime int    `json:"responseTime"`
}

// Actor represents the entity that performed an action
type Actor struct {
	Type string `json:"type"`
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UserAnalytics represents user analytics data
type UserAnalytics struct {
	Summary      AnalyticsSummary    `json:"summary"`
	TimeSeries   []TimeSeriesData    `json:"timeSeries"`
	Demographics UserDemographics    `json:"demographics"`
}

// AnalyticsSummary represents analytics summary
type AnalyticsSummary struct {
	TotalUsers        int64   `json:"totalUsers"`
	NewRegistrations  int64   `json:"newRegistrations"`
	ActiveUsers       int64   `json:"activeUsers"`
	RetentionRate     float64 `json:"retentionRate"`
}

// TimeSeriesData represents time series analytics data
type TimeSeriesData struct {
	Date          string `json:"date"`
	Registrations int64  `json:"registrations"`
	Logins        int64  `json:"logins"`
	ActiveUsers   int64  `json:"activeUsers"`
}

// UserDemographics represents user demographic data
type UserDemographics struct {
	ByRole   map[string]int64 `json:"byRole"`
	ByStatus map[string]int64 `json:"byStatus"`
}

// DashboardConfig represents user dashboard configuration (alias for backward compatibility)
type DashboardConfig = Config

// LayoutConfig represents layout configuration
type LayoutConfig struct {
	Theme            string       `json:"theme"`
	SidebarCollapsed bool         `json:"sidebarCollapsed"`
	GridLayout       []GridItem   `json:"gridLayout"`
}

// GridItem represents a grid layout item
type GridItem struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
	W  int    `json:"w"`
	H  int    `json:"h"`
}

// WidgetConfig represents widget configuration
type WidgetConfig struct {
	Enabled          []string         `json:"enabled"`
	RefreshIntervals map[string]int64 `json:"refreshIntervals"`
}

// NotificationConfig represents notification configuration
type NotificationConfig struct {
	Email   bool     `json:"email"`
	Browser bool     `json:"browser"`
	Types   []string `json:"types"`
}

// WebSocketMessage represents WebSocket message structure
type WebSocketMessage struct {
	Type      string                 `json:"type"`
	Channel   string                 `json:"channel,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Severity  string                 `json:"severity,omitempty"`
	Message   string                 `json:"message,omitempty"`
	Options   map[string]interface{} `json:"options,omitempty"`
}

// Pagination represents pagination information
type Pagination struct {
	Total   int64 `json:"total"`
	Limit   int   `json:"limit"`
	Offset  int   `json:"offset"`
	HasMore bool  `json:"hasMore"`
}
