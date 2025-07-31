package analytics

// ============================================================================
// ANALYTICS DATABASE MODELS
// ============================================================================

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

// ============================================================================
// ANALYTICS VIEW MODELS
// ============================================================================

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
