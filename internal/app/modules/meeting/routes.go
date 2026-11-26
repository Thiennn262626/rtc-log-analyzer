package meeting

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(api fiber.Router, authMw fiber.Handler, h *Handler) {
	meetings := api.Group("/meetings", authMw)
	meetings.Post("/", h.Create)
	meetings.Get("/", h.List)
	meetings.Get("/:id", h.GetByID)
	meetings.Put("/:id", h.Update)
	meetings.Delete("/:id", h.Delete)

	meetings.Post("/:id/logs", h.RegisterLogFile)
	meetings.Get("/:id/logs", h.ListLogFiles)
}
