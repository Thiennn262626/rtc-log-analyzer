package health

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/pkg/response"
)

type Handler struct {
	log *slog.Logger
}

func NewHandler(log *slog.Logger) *Handler {
	return &Handler{log: log}
}

func (h *Handler) Check(c fiber.Ctx) error {
	return response.OK(c, fiber.Map{
		"status":    "ok",
		"timestamp": time.Now().UTC(),
	}, "service is healthy")
}
