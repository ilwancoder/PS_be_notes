package notes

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

func (h *Handler) Create(c fiber.Ctx) error {
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
	}

	if req.Title == "" || req.Content == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "title and content are required", nil)
	}

	userId := c.Locals("userId").(string)
	note, err := h.service.Create(userId, req.Title, req.Content)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusCreated, true, "Note created", note)
}

func (h *Handler) List(c fiber.Ctx) error {
	userId := c.Locals("userId").(string)
	notes, err := h.service.List(userId)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "", notes)
}

func (h *Handler) Get(c fiber.Ctx) error {
	id := c.Params("id")
	userId := c.Locals("userId").(string)
	note, err := h.service.Get(id, userId)
	if err != nil {
		return response.JSON(c, fiber.StatusNotFound, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "", note)
}

func (h *Handler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	var req struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.Bind().Body(&req); err != nil {
		return response.JSON(c, fiber.StatusBadRequest, false, errs.ErrInvalidInput.Error(), nil)
	}

	if req.Title == "" || req.Content == "" {
		return response.JSON(c, fiber.StatusBadRequest, false, "title and content are required", nil)
	}

	userId := c.Locals("userId").(string)
	err := h.service.Update(id, userId, req.Title, req.Content)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "Note updated", nil)
}

func (h *Handler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	userId := c.Locals("userId").(string)
	err := h.service.Delete(id, userId)
	if err != nil {
		return response.JSON(c, fiber.StatusInternalServerError, false, err.Error(), nil)
	}
	return response.JSON(c, fiber.StatusOK, true, "Note deleted", nil)
}

// ListNotesByUser - Admin only endpoint to list notes by specific user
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
