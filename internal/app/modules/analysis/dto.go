package analysis

import (
	"rtc-log-analyzer/internal/app/modules/meeting"
	"rtc-log-analyzer/internal/model"
)

type AnalyzeRequest struct {
	Force bool `json:"force"`
}

type AnalyzeQueuedResponse struct {
	MeetingID string `json:"meetingId,omitempty"`
	LogFileID string `json:"logFileId,omitempty"`
	Queued    bool   `json:"queued"`
}

type MeetingOverviewResponse struct {
	Meeting       meeting.MeetingResponse       `json:"meeting"`
	Summary       *model.MeetingDiagnosisReport `json:"summary,omitempty"`
	UserSummaries []model.UserAudioSummary      `json:"userSummaries"`
	LogFiles      []meeting.LogFileResponse     `json:"logFiles"`
}

type UserDashboardResponse struct {
	Summary  *model.UserAudioSummary   `json:"summary"`
	Timeline []model.MinuteAudioMetric `json:"timeline"`
}
