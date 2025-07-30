package dashboard

import (
	"context"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"simple-notes/internal/domain/dashboard"
	"simple-notes/internal/shared/errs"
	"simple-notes/internal/shared/response"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetStatistics(c fiber.Ctx) error {
	stats, err := h.service.GetStatistics(context.Background())
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Statistics retrieved successfully", stats)
}

func (h *Handler) GetUserAnalytics(c fiber.Ctx) error {
	daysStr := c.Query("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid days parameter", nil)
	}

	analytics, err := h.service.GetUserAnalytics(context.Background(), days)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "User analytics retrieved successfully", analytics)
}

func (h *Handler) GetNotesAnalytics(c fiber.Ctx) error {
	daysStr := c.Query("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil || days <= 0 {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid days parameter", nil)
	}

	analytics, err := h.service.GetNotesAnalytics(context.Background(), days)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Notes analytics retrieved successfully", analytics)
}

func (h *Handler) GetSystemHealth(c fiber.Ctx) error {
	health, err := h.service.GetSystemHealth(context.Background())
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "System health retrieved successfully", health)
}

func (h *Handler) GetRecentActivities(c fiber.Ctx) error {
	limitStr := c.Query("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 || limit > 100 {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid limit parameter (1-100)", nil)
	}

	activities, err := h.service.GetRecentActivities(context.Background(), limit)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Recent activities retrieved successfully", activities)
}

func (h *Handler) GetDashboardConfig(c fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	config, err := h.service.GetDashboardConfig(context.Background(), userID)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Dashboard config retrieved successfully", config)
}

func (h *Handler) UpdateDashboardConfig(c fiber.Ctx) error {
	userID := c.Locals("userID").(string)

	var req dashboard.Config
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
	}

	// Ensure user can only update their own config
	req.UserID = userID

	// Validate refresh interval
	if req.RefreshInterval < 5 || req.RefreshInterval > 300 {
		return response.JSON(c, fiber.StatusBadRequest, false, "Refresh interval must be between 5 and 300 seconds", nil)
	}

	// Validate theme
	if req.Theme != "light" && req.Theme != "dark" {
		return response.JSON(c, fiber.StatusBadRequest, false, "Theme must be 'light' or 'dark'", nil)
	}

	err := h.service.UpdateDashboardConfig(context.Background(), &req)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "Dashboard config updated successfully", nil)
}
