package response

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/internal/model"
)

// Envelope defines the unified JSON response contract across all API endpoints.
type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func OK(c fiber.Ctx, data any, message ...string) error {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	return c.Status(fiber.StatusOK).JSON(Envelope{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

func Created(c fiber.Ctx, data any, message ...string) error {
	msg := "created"
	if len(message) > 0 {
		msg = message[0]
	}
	return c.Status(fiber.StatusCreated).JSON(Envelope{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

func Accepted(c fiber.Ctx, data any, message ...string) error {
	msg := "accepted"
	if len(message) > 0 {
		msg = message[0]
	}
	return c.Status(fiber.StatusAccepted).JSON(Envelope{
		Success: true,
		Message: msg,
		Data:    data,
	})
}

func Fail(c fiber.Ctx, status int, msg string) error {
	return c.Status(status).JSON(Envelope{
		Success: false,
		Error:   msg,
	})
}

// HandleError translates internal model sentinel errors into standard HTTP status codes.
func HandleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, model.ErrBadRequest):
		return Fail(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, model.ErrUnauthorized):
		return Fail(c, fiber.StatusUnauthorized, err.Error())
	case errors.Is(err, model.ErrForbidden):
		return Fail(c, fiber.StatusForbidden, err.Error())
	case errors.Is(err, model.ErrNotFound):
		return Fail(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, model.ErrConflict):
		return Fail(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, model.ErrAnalysisInProgress):
		return Fail(c, fiber.StatusConflict, err.Error())
	default:
		return Fail(c, fiber.StatusInternalServerError, err.Error())
	}
}
