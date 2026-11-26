package analysis

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/pkg/response"
)

type Handler struct {
	svc        Service
	dispatcher Dispatcher
	log        *slog.Logger
}

func NewHandler(svc Service, dispatcher Dispatcher, log *slog.Logger) *Handler {
	return &Handler{
		svc:        svc,
		dispatcher: dispatcher,
		log:        log,
	}
}

func (h *Handler) AnalyzeMeeting(c fiber.Ctx) error {
	var req AnalyzeRequest
	_ = c.Bind().Body(&req)

	meetingID := c.Params("id")
	if err := h.dispatcher.EnqueueMeeting(c, meetingID, req.Force); err != nil {
		return response.HandleError(c, err)
	}
	h.log.Info("meeting analysis queued", "meetingId", meetingID, "force", req.Force)
	return response.Accepted(c, AnalyzeQueuedResponse{
		MeetingID: meetingID,
		Queued:    true,
	}, "meeting analysis queued")
}

func (h *Handler) AnalyzeLogFile(c fiber.Ctx) error {
	var req AnalyzeRequest
	_ = c.Bind().Body(&req)

	fileID := c.Params("fileId")
	if err := h.dispatcher.EnqueueLogFile(c, fileID, req.Force); err != nil {
		return response.HandleError(c, err)
	}
	h.log.Info("log file analysis queued", "logFileId", fileID, "force", req.Force)
	return response.Accepted(c, AnalyzeQueuedResponse{
		LogFileID: fileID,
		Queued:    true,
	}, "log file analysis queued")
}

func (h *Handler) MeetingOverview(c fiber.Ctx) error {
	res, err := h.svc.GetMeetingOverview(c, c.Params("id"))
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res)
}

func (h *Handler) MeetingTimeline(c fiber.Ctx) error {
	res, err := h.svc.GetMeetingTimeline(c, c.Params("id"))
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res)
}

func (h *Handler) UserDashboard(c fiber.Ctx) error {
	res, err := h.svc.GetUserDashboard(c, c.Params("id"), c.Params("userId"))
	if err != nil {
		return response.HandleError(c, err)
	}
	return response.OK(c, res)
}
