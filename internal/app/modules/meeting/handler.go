package meeting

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

func (h *Handler) Create(c fiber.Ctx) error {
	var req CreateMeetingRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "invalid JSON payload")
	}

	res, err := h.svc.Create(c, middlewares.GetUserID(c), req)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.Created(c, res, "meeting created")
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
	var req UpdateMeetingRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "invalid JSON payload")
	}

	res, err := h.svc.Update(c, c.Params("id"), req)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res, "meeting updated")
}

func (h *Handler) Delete(c fiber.Ctx) error {
	if err := h.svc.Delete(c, c.Params("id")); err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, nil, "meeting deleted")
}

func (h *Handler) RegisterLogFile(c fiber.Ctx) error {
	var req RegisterLogFileRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "invalid JSON payload")
	}

	res, err := h.svc.RegisterLogFile(c, c.Params("id"), req)
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.Created(c, res, "log file registered")
}

func (h *Handler) ListLogFiles(c fiber.Ctx) error {
	res, err := h.svc.ListLogFiles(c, c.Params("id"))
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res)
}
