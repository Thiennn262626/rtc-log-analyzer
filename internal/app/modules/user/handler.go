package user

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/pkg/response"
)

type Handler struct {
	svc Service
	log *slog.Logger
}

func NewHandler(svc Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

func (h *Handler) List(c fiber.Ctx) error {
	limit, offset := response.ParsePagination(c)
	res, err := h.svc.List(c, limit, offset)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res)
}

func (h *Handler) GetByID(c fiber.Ctx) error {
	res, err := h.svc.GetByID(c, c.Params("id"))
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res)
}

func (h *Handler) Update(c fiber.Ctx) error {
	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "invalid JSON payload")
	}
	res, err := h.svc.Update(c, c.Params("id"), req)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res, "user updated")
}

func (h *Handler) Delete(c fiber.Ctx) error {
	if err := h.svc.Delete(c, c.Params("id")); err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, nil, "user deleted")
}
