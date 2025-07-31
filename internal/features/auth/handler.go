package auth

import (
	"simple-notes/internal/shared/errs"
	"simple-notes/internal/shared/response"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

// Register - Public user registration
func (h *Handler) Register(c fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
	}

	if req.Email == "" || req.Password == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "email and password are required", nil)
	}

	user, err := h.service.Register(req.Email, req.Password)
	if err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusCreated, true, "User registered successfully", user)
}

// Login - User authentication
func (h *Handler) Login(c fiber.Ctx) error {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
	}

	if req.Email == "" || req.Password == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "email and password are required", nil)
	}

	device := c.Get("User-Agent")
	ip := c.IP()

	token, err := h.service.Login(req.Email, req.Password, device, ip)
	if err != nil {
		return response.JSON(c, fiber.StatusUnauthorized, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "Login successful", map[string]string{"token": token})
}

// Refresh - Token refresh
func (h *Handler) Refresh(c fiber.Ctx) error {
	var req struct {
		Token string `json:"token"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
	}

	if req.Token == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "token is required", nil)
	}

	newToken, err := h.service.Refresh(req.Token)
	if err != nil {
		return response.JSON(c, fiber.StatusUnauthorized, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "Token refreshed", map[string]string{"token": newToken})
}
