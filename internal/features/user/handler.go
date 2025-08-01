package user

import (
	"errors"
	"simple-notes/internal/shared/errs"
	"simple-notes/internal/shared/response"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

// CreateUser - Admin creates user (different from self-registration)
func (h *Handler) CreateUser(c fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid request body", nil)
	}

	if req.Email == "" || req.Password == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "Email and password are required", nil)
	}
	if len(req.Password) < 8 {
		return response.JSON(c, fiber.StatusBadRequest, false, "Password must be at least 8 characters", nil)
	}

	// Default role if not specified
	if req.Role == "" {
		req.Role = "user"
	}

	user, err := h.service.CreateUser(req.Email, req.Password, req.Role)
	if err != nil {
		if errors.Is(err, errs.ErrUserExists) {
			return response.JSON(c, fiber.StatusConflict, false, "Email already exists", nil)
		}
		return response.JSON(c, fiber.StatusBadRequest, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusCreated, true, "User created successfully", user)
}

// ListUsers - Admin lists all users
func (h *Handler) ListUsers(c fiber.Ctx) error {
	// Parse query parameters for pagination
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := h.service.ListUsers(page, limit)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}

	result := map[string]interface{}{
		"users": users,
		"pagination": map[string]interface{}{
			"page":  page,
			"limit": limit,
			"total": total,
		},
	}

	return response.JSON(c, fiber.StatusOK, true, "Users retrieved successfully", result)
}

// ListUsersWithStats - Admin lists all users with detailed statistics
func (h *Handler) ListUsersWithStats(c fiber.Ctx) error {
	// Parse query parameters for pagination
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Add debug logging
	h.service.logger.Info("ListUsersWithStats called", 
		zap.Int("page", page), 
		zap.Int("limit", limit))

	result, err := h.service.ListUsersWithStats(page, limit)
	if err != nil {
		// Log error for debugging but don't expose internal errors to user
		h.service.logger.Error("Failed to list users with stats", zap.Error(err))
		
		// Check if it's a "not found" error and return appropriate response
		if errors.Is(err, errs.ErrNotFound) {
			return response.JSON(c, fiber.StatusNotFound, false, "No users found", nil)
		}
		
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to retrieve users", nil)
	}

	// Add debug logging for successful response
	h.service.logger.Info("ListUsersWithStats successful", 
		zap.Int("userCount", len(result.Users)),
		zap.Int("total", result.Pagination.Total))

	return response.JSON(c, fiber.StatusOK, true, "Users with statistics retrieved successfully", result)
}

// GetUser - Admin gets user by ID
func (h *Handler) GetUser(c fiber.Ctx) error {
	userID := c.Params("id")
	if userID == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "User ID is required", nil)
	}

	user, err := h.service.GetUser(userID)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return response.JSON(c, fiber.StatusNotFound, false, "User not found", nil)
		}
		return response.JSON(c, fiber.StatusInternalServerError, false, "Failed to retrieve user", nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "User retrieved successfully", user)
}

// UpdateUser - Admin updates user
func (h *Handler) UpdateUser(c fiber.Ctx) error {
	userID := c.Params("id")
	if userID == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "User ID is required", nil)
	}

	var req struct {
		Email    *string `json:"email,omitempty"`
		Password *string `json:"password,omitempty"`
		Role     *string `json:"role,omitempty"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid request body", nil)
	}

	if req.Password != nil && len(*req.Password) < 8 {
		return response.JSON(c, fiber.StatusBadRequest, false, "Password must be at least 8 characters", nil)
	}

	user, err := h.service.UpdateUser(userID, req.Email, req.Password, req.Role)
	if err != nil {
		if errors.Is(err, errs.ErrUserExists) {
			return response.JSON(c, fiber.StatusConflict, false, "Email already exists", nil)
		}
		if errors.Is(err, errs.ErrNotFound) {
			return response.JSON(c, fiber.StatusNotFound, false, "User not found", nil)
		}
		return response.JSON(c, fiber.StatusBadRequest, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "User updated successfully", user)
}

// DeleteUser - Admin deletes user
func (h *Handler) DeleteUser(c fiber.Ctx) error {
	userID := c.Params("id")
	if userID == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "User ID is required", nil)
	}

	err := h.service.DeleteUser(userID)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return response.JSON(c, fiber.StatusNotFound, false, "User not found", nil)
		}
		return response.JSON(c, fiber.StatusBadRequest, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "User deleted successfully", nil)
}

// ChangeUserRole - Admin changes user role
func (h *Handler) ChangeUserRole(c fiber.Ctx) error {
	userID := c.Params("id")
	if userID == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "User ID is required", nil)
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, "Invalid request body", nil)
	}

	if req.Role == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "Role is required", nil)
	}

	user, err := h.service.ChangeUserRole(userID, req.Role)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return response.JSON(c, fiber.StatusNotFound, false, "User not found", nil)
		}
		return response.JSON(c, fiber.StatusBadRequest, false, err.Error(), nil)
	}

	return response.JSON(c, fiber.StatusOK, true, "User role updated successfully", user)
}
