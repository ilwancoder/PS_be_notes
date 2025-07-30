package response

import (
	"github.com/gofiber/fiber/v3"
)

type Response struct {
	Code    int         `json:"code"`
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

func JSON(c fiber.Ctx, code int, success bool, message string, data interface{}) error {
	return c.Status(code).JSON(Response{
		Code:    code,
		Success: success,
		Message: message,
		Data:    data,
	})
}
