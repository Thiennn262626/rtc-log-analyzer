package meeting

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"rtc-log-analyzer/internal/model"
)

type Service interface {
	Create(ctx context.Context, userID string, req CreateMeetingRequest) (MeetingResponse, error)
	GetByID(ctx context.Context, id string) (MeetingResponse, error)
	List(ctx context.Context, limit, offset int64) (ListMeetingsResponse, error)
	Update(ctx context.Context, id string, req UpdateMeetingRequest) (MeetingResponse, error)
	Delete(ctx context.Context, id string) error

	RegisterLogFile(ctx context.Context, meetingID string, req RegisterLogFileRequest) (LogFileResponse, error)
	ListLogFiles(ctx context.Context, meetingID string) ([]LogFileResponse, error)
}

type service struct {
	repo          Repository
	defaultBucket string
	log           *slog.Logger
}

func NewService(repo Repository, defaultBucket string, log *slog.Logger) Service {
	return &service{
		repo:          repo,
		defaultBucket: defaultBucket,
		log:           log,
	}
}

func (s *service) Create(ctx context.Context, userID string, req CreateMeetingRequest) (MeetingResponse, error) {
	if strings.TrimSpace(req.Title) == "" {
		return MeetingResponse{}, fmt.Errorf("%w: meeting title is required", model.ErrBadRequest)
	}

	m := &model.Meeting{
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		StartedAt:   req.StartedAt,
		EndedAt:     req.EndedAt,
		CreatedBy:   userID,
	}
	if err := s.repo.CreateMeeting(ctx, m); err != nil {
		return MeetingResponse{}, err
	}

	s.log.Info("meeting created", "meetingId", m.ID, "createdBy", userID)
	return ToMeetingResponse(m), nil
}

func (s *service) GetByID(ctx context.Context, id string) (MeetingResponse, error) {
	m, err := s.repo.FindMeetingByID(ctx, id)
	if err != nil {
		return MeetingResponse{}, err
	}
	return ToMeetingResponse(m), nil
}

func (s *service) List(ctx context.Context, limit, offset int64) (ListMeetingsResponse, error) {
	meetings, total, err := s.repo.ListMeetings(ctx, limit, offset)
	if err != nil {
		return ListMeetingsResponse{}, err
	}
	items := make([]MeetingResponse, 0, len(meetings))
	for i := range meetings {
		items = append(items, ToMeetingResponse(&meetings[i]))
	}
	return ListMeetingsResponse{
		Items:  items,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}, nil
}

func (s *service) Update(ctx context.Context, id string, req UpdateMeetingRequest) (MeetingResponse, error) {
	m, err := s.repo.FindMeetingByID(ctx, id)
	if err != nil {
		return MeetingResponse{}, err
	}
	if strings.TrimSpace(req.Title) != "" {
		m.Title = strings.TrimSpace(req.Title)
	}
	if req.Description != "" {
		m.Description = strings.TrimSpace(req.Description)
	}
	if req.StartedAt != nil {
		m.StartedAt = req.StartedAt
	}
	if req.EndedAt != nil {
		m.EndedAt = req.EndedAt
	}
	if err := s.repo.UpdateMeeting(ctx, m); err != nil {
		return MeetingResponse{}, err
	}

	s.log.Info("meeting updated", "meetingId", id)
	return ToMeetingResponse(m), nil
}

func (s *service) Delete(ctx context.Context, id string) error {
	if err := s.repo.DeleteMeeting(ctx, id); err != nil {
		return err
	}
	s.log.Info("meeting deleted", "meetingId", id)
	return nil
}

// RegisterLogFile records an S3 log file pushed by Service A for a participant in a meeting.
func (s *service) RegisterLogFile(ctx context.Context, meetingID string, req RegisterLogFileRequest) (LogFileResponse, error) {
	userID := strings.TrimSpace(req.UserID)
	s3Key := strings.TrimSpace(req.S3Key)
	if strings.TrimSpace(meetingID) == "" || userID == "" || s3Key == "" {
		return LogFileResponse{}, fmt.Errorf("%w: meetingId, userId and s3Key are required", model.ErrBadRequest)
	}

	if _, err := s.repo.FindMeetingByID(ctx, meetingID); err != nil {
		return LogFileResponse{}, err
	}

	bucket := strings.TrimSpace(req.S3Bucket)
	if bucket == "" {
		bucket = s.defaultBucket
	}

	file := &model.MeetingLogFile{
		MeetingID: meetingID,
		UserID:    userID,
		S3Bucket:  bucket,
		S3Key:     s3Key,
		Status:    model.LogStatusPending,
	}
	if err := s.repo.RegisterLogFile(ctx, file); err != nil {
		return LogFileResponse{}, err
	}

	s.log.Info("registered participant log file", "meetingId", meetingID, "userId", userID, "logFileId", file.ID, "s3Key", s3Key)
	return ToLogFileResponse(file), nil
}

func (s *service) ListLogFiles(ctx context.Context, meetingID string) ([]LogFileResponse, error) {
	if _, err := s.repo.FindMeetingByID(ctx, meetingID); err != nil {
		return nil, err
	}
	files, err := s.repo.ListLogFilesByMeeting(ctx, meetingID)
	if err != nil {
		return nil, err
	}
	res := make([]LogFileResponse, 0, len(files))
	for i := range files {
		res = append(res, ToLogFileResponse(&files[i]))
	}
	return res, nil
}
