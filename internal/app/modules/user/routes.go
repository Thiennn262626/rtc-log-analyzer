package user

import (
	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/internal/middlewares"
	"rtc-log-analyzer/internal/model"
)

func RegisterRoutes(api fiber.Router, authMw fiber.Handler, h *Handler) {
	users := api.Group("/users", authMw)
	users.Get("/", h.List)
	users.Get("/:id", h.GetByID)
	users.Put("/:id", middlewares.RequireRoles(model.RoleAdmin), h.Update)
	users.Delete("/:id", middlewares.RequireRoles(model.RoleAdmin), h.Delete)
}
