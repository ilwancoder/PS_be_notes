package dashboard

import (
	"simple-notes/internal/domain/dashboard"
	"simple-notes/internal/shared/response"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

// GetStatistics handles GET /api/v1/dashboard/statistics
func (h *Handler) GetStatistics(c fiber.Ctx) error {
	stats, err := h.service.GetStatistics()
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to get statistics", nil)
	}

	// Get average notes per user
	avgNotes, err := h.service.GetAverageNotesPerUser()
	if err != nil {
		avgNotes = 0
	}

	// Create enhanced response with average notes
	result := map[string]interface{}{
		"totalUsers":          stats.TotalUsers,
		"activeUsers":         stats.ActiveUsers,
		"totalNotes":          stats.TotalNotes,
		"averageNotesPerUser": avgNotes,
		"newUsers":            stats.NewUsers,
		"usersToday":          stats.UsersToday,
		"notesToday":          stats.NotesToday,
	}

	return response.JSON(c, fiber.StatusOK, true, "Statistics retrieved successfully", result)
}

// GetUserAnalytics handles GET /api/v1/dashboard/analytics/users
func (h *Handler) GetUserAnalytics(c fiber.Ctx) error {
	analytics, err := h.service.GetUserAnalytics()
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to get user analytics", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "User analytics retrieved successfully", analytics)
}

// GetNotesAnalytics handles GET /api/v1/dashboard/analytics/notes
func (h *Handler) GetNotesAnalytics(c fiber.Ctx) error {
	analytics, err := h.service.GetNotesAnalytics()
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to get notes analytics", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Notes analytics retrieved successfully", analytics)
}

// GetSystemHealth handles GET /api/v1/dashboard/health
func (h *Handler) GetSystemHealth(c fiber.Ctx) error {
	health, err := h.service.GetSystemHealth()
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to get system health", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "System health retrieved successfully", health)
}

// GetRecentActivities handles GET /api/v1/dashboard/activities
func (h *Handler) GetRecentActivities(c fiber.Ctx) error {
	activities, err := h.service.GetRecentActivities()
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to get recent activities", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Recent activities retrieved successfully", activities)
}

// GetDashboardConfig handles GET /api/v1/dashboard/config
func (h *Handler) GetDashboardConfig(c fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	config, err := h.service.GetDashboardConfig(userID)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to get dashboard config", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Dashboard config retrieved successfully", config)
}

// UpdateDashboardConfig handles PUT /api/v1/dashboard/config
func (h *Handler) UpdateDashboardConfig(c fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req struct {
		Theme           string   `json:"theme"`
		RefreshInterval int      `json:"refreshInterval"`
		Widgets         []string `json:"widgets"`
		Layout          string   `json:"layout"`
	}

	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid request body", nil)
	}

	config := &dashboard.Config{
		UserID:          userID,
		Theme:           req.Theme,
		RefreshInterval: req.RefreshInterval,
		Widgets:         req.Widgets,
		Layout:          req.Layout,
	}

	if err := h.service.UpdateDashboardConfig(config); err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to update dashboard config", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Dashboard config updated successfully", config)
}
