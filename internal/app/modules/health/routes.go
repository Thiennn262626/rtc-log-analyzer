package health

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(api fiber.Router, h *Handler) {
	api.Get("/health", h.Check)
}
