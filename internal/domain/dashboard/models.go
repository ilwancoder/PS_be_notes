package dashboard

import (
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
	UserEmail   *string                `json:"userEmail" db:"user_email"`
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
// DASHBOARD STATISTICS MODELS
// ============================================================================

// Statistics represents the main dashboard statistics
type Statistics struct {
	TotalUsers          int     `json:"totalUsers"`
	ActiveUsers         int     `json:"activeUsers"`
	TotalNotes          int     `json:"totalNotes"`
	AverageNotesPerUser float64 `json:"averageNotesPerUser"`
	NewUsers            int     `json:"newUsers"`
	UsersToday          int     `json:"usersToday"`
	NotesToday          int     `json:"notesToday"`
}

// ============================================================================
// USER ANALYTICS MODELS
// ============================================================================

// UserAnalytics represents comprehensive user analytics data
type UserAnalytics struct {
	RegistrationTrends []RegistrationTrend `json:"registrationTrends"`
	Demographics       Demographics        `json:"demographics"`
}

// RegistrationTrend represents daily registration data
type RegistrationTrend struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// Demographics represents user demographic breakdown
type Demographics struct {
	RoleDistribution map[string]int `json:"roleDistribution"`
	ActivityPatterns ActivityPattern `json:"activityPatterns"`
}

// ActivityPattern represents user activity patterns
type ActivityPattern struct {
	Daily   int `json:"daily"`
	Weekly  int `json:"weekly"`
	Monthly int `json:"monthly"`
}

// ============================================================================
// NOTES ANALYTICS MODELS
// ============================================================================

// NotesAnalytics represents comprehensive notes analytics data
type NotesAnalytics struct {
	CreationTrends   []CreationTrend      `json:"creationTrends"`
	ActivityPatterns NotesActivityPattern `json:"activityPatterns"`
}

// CreationTrend represents daily notes creation data
type CreationTrend struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// NotesActivityPattern represents notes activity patterns
type NotesActivityPattern struct {
	AverageLength   int   `json:"averageLength"`
	MostActiveHours []int `json:"mostActiveHours"`
}

// ============================================================================
// SYSTEM HEALTH MODELS
// ============================================================================

// SystemHealth represents comprehensive system health status
type SystemHealth struct {
	Database DatabaseHealth `json:"database"`
	System   SystemMetrics  `json:"system"`
	API      APIMetrics     `json:"api"`
}

// DatabaseHealth represents database health metrics
type DatabaseHealth struct {
	Status         string         `json:"status"`
	ConnectionPool ConnectionPool `json:"connectionPool"`
	ResponseTime   string         `json:"responseTime"`
}

// ConnectionPool represents database connection pool status
type ConnectionPool struct {
	Active int `json:"active"`
	Idle   int `json:"idle"`
	Max    int `json:"max"`
}

// SystemMetrics represents system resource metrics
type SystemMetrics struct {
	Uptime      string `json:"uptime"`
	MemoryUsage string `json:"memoryUsage"`
	CPUUsage    string `json:"cpuUsage"`
	DiskUsage   string `json:"diskUsage"`
}

// APIMetrics represents API performance metrics
type APIMetrics struct {
	RequestsPerMinute   int    `json:"requestsPerMinute"`
	AverageResponseTime string `json:"averageResponseTime"`
	ErrorRate           string `json:"errorRate"`
}

// ============================================================================
// RECENT ACTIVITIES MODELS
// ============================================================================

// RecentActivities represents recent activities response
type RecentActivities struct {
	Activities []ActivityDetail `json:"activities"`
	Pagination Pagination       `json:"pagination"`
}

// ActivityDetail represents detailed activity information
type ActivityDetail struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	UserID    string                 `json:"userId"`
	UserEmail string                 `json:"userEmail"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details"`
}

// Pagination represents pagination information
type Pagination struct {
	Total   int  `json:"total"`
	Page    int  `json:"page"`
	Limit   int  `json:"limit"`
	HasNext bool `json:"hasNext"`
}
