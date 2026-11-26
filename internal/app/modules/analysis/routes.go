package analysis

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(api fiber.Router, authMw fiber.Handler, h *Handler) {
	meetings := api.Group("/meetings", authMw)
	meetings.Post("/:id/analyze", h.AnalyzeMeeting)
	meetings.Get("/:id/overview", h.MeetingOverview)
	meetings.Get("/:id/timeline", h.MeetingTimeline)
	meetings.Get("/:id/users/:userId/dashboard", h.UserDashboard)

	logs := api.Group("/logs", authMw)
	logs.Post("/:fileId/analyze", h.AnalyzeLogFile)
}
