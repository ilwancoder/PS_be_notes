package admin

import (
	"simple-notes/internal/shared/response"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) ListUsers(c fiber.Ctx) error {
	users, err := h.service.ListUsers()
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "", users)
}

func (h *Handler) ListNotesByUser(c fiber.Ctx) error {
	userId := c.Params("userId")
	if userId == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "userId is required", nil)
	}
	notes, err := h.service.ListNotesByUser(userId)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "", notes)
}
