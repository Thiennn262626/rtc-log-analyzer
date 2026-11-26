package auth

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/internal/middlewares"
	"rtc-log-analyzer/pkg/response"
)

type Handler struct {
	svc Service
	log *slog.Logger
}

func NewHandler(svc Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) Register(c fiber.Ctx) error {
	var req RegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "invalid JSON payload")
	}

	user, err := h.svc.Register(c, req)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.Created(c, user, "account registered successfully")
}

func (h *Handler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "invalid JSON payload")
	}

	res, err := h.svc.Login(c, req)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res, "login successful")
}

func (h *Handler) Logout(c fiber.Ctx) error {
	h.log.Info("user logged out", "userId", middlewares.GetUserID(c))
	return response.OK(c, nil, "logged out successfully")
}

func (h *Handler) Me(c fiber.Ctx) error {
	user, err := h.svc.GetMe(c, middlewares.GetUserID(c))
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, user)
}
