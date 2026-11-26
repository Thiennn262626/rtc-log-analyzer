package auth

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(api fiber.Router, authMw fiber.Handler, h *Handler) {
	group := api.Group("/auth")
	group.Post("/register", h.Register)
	group.Post("/login", h.Login)

	group.Post("/logout", authMw, h.Logout)
	group.Get("/me", authMw, h.Me)
}
