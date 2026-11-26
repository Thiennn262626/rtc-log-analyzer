package meeting

import (
	"time"

	"rtc-log-analyzer/internal/model"
)

type CreateMeetingRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	StartedAt   *time.Time `json:"startedAt"`
	EndedAt     *time.Time `json:"endedAt"`
}

type UpdateMeetingRequest struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	StartedAt   *time.Time `json:"startedAt"`
	EndedAt     *time.Time `json:"endedAt"`
}

type RegisterLogFileRequest struct {
	UserID   string `json:"userId"`
	S3Bucket string `json:"s3Bucket"`
	S3Key    string `json:"s3Key"`
}

type MeetingResponse struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	StartedAt   *time.Time `json:"startedAt,omitempty"`
	EndedAt     *time.Time `json:"endedAt,omitempty"`
	CreatedBy   string     `json:"createdBy"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type ListMeetingsResponse struct {
	Items  []MeetingResponse `json:"items"`
	Total  int64             `json:"total"`
	Limit  int64             `json:"limit"`
	Offset int64             `json:"offset"`
}

type LogFileResponse struct {
	ID           string          `json:"id"`
	MeetingID    string          `json:"meetingId"`
	UserID       string          `json:"userId"`
	S3Bucket     string          `json:"s3Bucket"`
	S3Key        string          `json:"s3Key"`
	Status       model.LogStatus `json:"status"`
	LockedAt     *time.Time      `json:"lockedAt,omitempty"`
	ActiveRunID  string          `json:"activeRunId,omitempty"`
	ErrorMessage string          `json:"errorMessage,omitempty"`
	CreatedAt    time.Time       `json:"createdAt"`
	UpdatedAt    time.Time       `json:"updatedAt"`
}

func ToMeetingResponse(m *model.Meeting) MeetingResponse {
	if m == nil {
		return MeetingResponse{}
	}
	return MeetingResponse{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		StartedAt:   m.StartedAt,
		EndedAt:     m.EndedAt,
		CreatedBy:   m.CreatedBy,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func ToLogFileResponse(f *model.MeetingLogFile) LogFileResponse {
	if f == nil {
		return LogFileResponse{}
	}
	return LogFileResponse{
		ID:           f.ID,
		MeetingID:    f.MeetingID,
		UserID:       f.UserID,
		S3Bucket:     f.S3Bucket,
		S3Key:        f.S3Key,
		Status:       f.Status,
		LockedAt:     f.LockedAt,
		ActiveRunID:  f.ActiveRunID,
		ErrorMessage: f.ErrorMessage,
		CreatedAt:    f.CreatedAt,
		UpdatedAt:    f.UpdatedAt,
	}
}
