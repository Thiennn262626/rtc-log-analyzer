package model

import "time"

type LogStatus string

const (
	LogStatusPending    LogStatus = "PENDING"
	LogStatusProcessing LogStatus = "PROCESSING"
	LogStatusCompleted  LogStatus = "COMPLETED"
	LogStatusFailed     LogStatus = "FAILED"
)

// Meeting represents a WebRTC meeting session stored in MongoDB.
type Meeting struct {
	ID          string     `bson:"_id,omitempty"`
	Title       string     `bson:"title"`
	Description string     `bson:"description"`
	StartedAt   *time.Time `bson:"startedAt,omitempty"`
	EndedAt     *time.Time `bson:"endedAt,omitempty"`
	CreatedBy   string     `bson:"createdBy"`
	CreatedAt   time.Time  `bson:"createdAt"`
	UpdatedAt   time.Time  `bson:"updatedAt"`
}

// MeetingLogFile represents one participant's raw WebRTC log file stored in MinIO/S3.
type MeetingLogFile struct {
	ID           string     `bson:"_id,omitempty"`
	MeetingID    string     `bson:"meetingId"`
	UserID       string     `bson:"userId"`
	S3Bucket     string     `bson:"s3Bucket"`
	S3Key        string     `bson:"s3Key"`
	Status       LogStatus  `bson:"status"`
	LockedAt     *time.Time `bson:"lockedAt,omitempty"`
	WorkerID     string     `bson:"workerId,omitempty"`
	ActiveRunID  string     `bson:"activeRunId,omitempty"`
	ErrorMessage string     `bson:"errorMessage,omitempty"`
	CreatedAt    time.Time  `bson:"createdAt"`
	UpdatedAt    time.Time  `bson:"updatedAt"`
}
