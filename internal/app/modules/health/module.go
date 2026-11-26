package health

import (
	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/pkg/logger"
)

type Module struct {
	handler *Handler
}

func NewModule(appName string) *Module {
	h := NewHandler(logger.ForLayer(appName, "health", "handler"))
	return &Module{handler: h}
}

func (m *Module) Register(api fiber.Router) {
	RegisterRoutes(api, m.handler)
}
