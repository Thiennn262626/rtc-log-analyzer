package analysis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
	"rtc-log-analyzer/internal/app/modules/meeting"
	"rtc-log-analyzer/internal/core/analyzer"
	"rtc-log-analyzer/internal/db"
	"rtc-log-analyzer/internal/model"
)

// LogFileStore narrows the dependency needed from the meeting module.
type LogFileStore interface {
	FindMeetingByID(ctx context.Context, id string) (*model.Meeting, error)
	FindLogFileByID(ctx context.Context, id string) (*model.MeetingLogFile, error)
	ListLogFilesByMeeting(ctx context.Context, meetingID string) ([]model.MeetingLogFile, error)
	AcquireLogLock(ctx context.Context, logFileID, workerID string, staleAfter time.Duration, force bool) (*model.MeetingLogFile, error)
	CompleteLogAnalysis(ctx context.Context, logFileID, runID string) error
	FailLogAnalysis(ctx context.Context, logFileID, errMsg string) error
}

type Service interface {
	ProcessLogFile(ctx context.Context, logFileID string, force bool) (*model.UserAnalysisResult, error)
	ProcessMeeting(ctx context.Context, meetingID string, force bool) error
	GetMeetingOverview(ctx context.Context, meetingID string) (*MeetingOverviewResponse, error)
	GetMeetingTimeline(ctx context.Context, meetingID string) ([]model.MinuteAudioMetric, error)
	GetUserDashboard(ctx context.Context, meetingID, userID string) (*UserDashboardResponse, error)
}

type service struct {
	repo        Repository
	logStore    LogFileStore
	storage     db.ObjectStorage
	workerID    string
	concurrency int
	staleAfter  time.Duration
	log         *slog.Logger
}

func NewService(
	repo Repository,
	logStore LogFileStore,
	storage db.ObjectStorage,
	workerID string,
	concurrency int,
	staleAfter time.Duration,
	log *slog.Logger,
) Service {
	if concurrency <= 0 {
		concurrency = 5
	}
	if staleAfter <= 0 {
		staleAfter = 5 * time.Minute
	}
	return &service{
		repo:        repo,
		logStore:    logStore,
		storage:     storage,
		workerID:    workerID,
		concurrency: concurrency,
		staleAfter:  staleAfter,
		log:         log,
	}
}

func (s *service) ProcessLogFile(ctx context.Context, logFileID string, force bool) (*model.UserAnalysisResult, error) {
	lockedFile, err := s.logStore.AcquireLogLock(ctx, logFileID, s.workerID, s.staleAfter, force)
	if err != nil {
		return nil, err
	}

	result, procErr := s.executeAnalysis(ctx, lockedFile)
	if procErr != nil {
		if failErr := s.logStore.FailLogAnalysis(context.Background(), logFileID, procErr.Error()); failErr != nil {
			s.log.Error("failed to mark log analysis as FAILED", "logFileId", logFileID, "error", failErr)
		}
		return nil, procErr
	}
	return result, nil
}

func (s *service) executeAnalysis(ctx context.Context, file *model.MeetingLogFile) (*model.UserAnalysisResult, error) {
	stream, err := s.storage.GetObjectStream(ctx, file.S3Bucket, file.S3Key)
	if err != nil {
		return nil, fmt.Errorf("open s3 stream (%s/%s): %w", file.S3Bucket, file.S3Key, err)
	}
	defer stream.Close()

	res, err := analyzer.AnalyzeLogStream(ctx, file.MeetingID, file.UserID, stream)
	if err != nil {
		return nil, fmt.Errorf("analyze stream: %w", err)
	}

	runID := uuid.NewString()
	if err := s.repo.BatchInsertMinuteMetrics(ctx, file.MeetingID, file.UserID, runID, res.Timeline); err != nil {
		return nil, fmt.Errorf("insert timeline to clickhouse: %w", err)
	}

	res.Summary.LogFileID = file.ID
	res.Summary.ActiveRunID = runID
	res.Summary.Diagnosis = res.Diagnosis
	if err := s.repo.UpsertUserSummary(ctx, &res.Summary); err != nil {
		return nil, fmt.Errorf("upsert user summary to mongodb: %w", err)
	}

	if err := s.logStore.CompleteLogAnalysis(ctx, file.ID, runID); err != nil {
		return nil, fmt.Errorf("mark log completed: %w", err)
	}

	if err := s.refreshMeetingSummary(ctx, file.MeetingID); err != nil {
		s.log.Warn("failed to refresh meeting summary", "meetingId", file.MeetingID, "error", err)
	}

	s.log.Info("completed log file analysis",
		"meetingId", file.MeetingID,
		"userId", file.UserID,
		"logFileId", file.ID,
		"runId", runID,
		"mos", res.Summary.MOS,
		"score", res.Summary.Scores.AverageScore,
	)

	return res, nil
}

func (s *service) ProcessMeeting(ctx context.Context, meetingID string, force bool) error {
	files, err := s.logStore.ListLogFilesByMeeting(ctx, meetingID)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("%w: no log files found for meeting", model.ErrNotFound)
	}

	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(s.concurrency)

	for _, file := range files {
		fileID := file.ID
		g.Go(func() error {
			if _, procErr := s.ProcessLogFile(gCtx, fileID, force); procErr != nil {
				if errors.Is(procErr, model.ErrAnalysisInProgress) || errors.Is(procErr, model.ErrConflict) {
					return nil
				}
				return procErr
			}
			return nil
		})
	}

	return g.Wait()
}

func (s *service) refreshMeetingSummary(ctx context.Context, meetingID string) error {
	summaries, err := s.repo.ListUserSummariesByMeeting(ctx, meetingID)
	if err != nil {
		return err
	}

	inputs := make([]model.UserAnalysisResult, 0, len(summaries))
	for _, sum := range summaries {
		inputs = append(inputs, model.UserAnalysisResult{
			Summary:   sum,
			Diagnosis: sum.Diagnosis,
		})
	}

	report := analyzer.DiagnoseMeeting(meetingID, inputs)
	return s.repo.UpsertMeetingSummary(ctx, &report)
}

func (s *service) GetMeetingOverview(ctx context.Context, meetingID string) (*MeetingOverviewResponse, error) {
	overview := &MeetingOverviewResponse{}
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		m, err := s.logStore.FindMeetingByID(gCtx, meetingID)
		if err != nil {
			return err
		}
		overview.Meeting = meeting.ToMeetingResponse(m)
		return nil
	})

	g.Go(func() error {
		rep, err := s.repo.FindMeetingSummary(gCtx, meetingID)
		if err != nil && !errors.Is(err, model.ErrNotFound) {
			return err
		}
		overview.Summary = rep
		return nil
	})

	g.Go(func() error {
		users, err := s.repo.ListUserSummariesByMeeting(gCtx, meetingID)
		if err != nil {
			return err
		}
		overview.UserSummaries = users
		return nil
	})

	g.Go(func() error {
		files, err := s.logStore.ListLogFilesByMeeting(gCtx, meetingID)
		if err != nil {
			return err
		}
		items := make([]meeting.LogFileResponse, 0, len(files))
		for i := range files {
			items = append(items, meeting.ToLogFileResponse(&files[i]))
		}
		overview.LogFiles = items
		return nil
	})

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return overview, nil
}

func (s *service) GetMeetingTimeline(ctx context.Context, meetingID string) ([]model.MinuteAudioMetric, error) {
	if _, err := s.logStore.FindMeetingByID(ctx, meetingID); err != nil {
		return nil, err
	}

	summaries, err := s.repo.ListUserSummariesByMeeting(ctx, meetingID)
	if err != nil {
		return nil, err
	}

	activeRunIDs := make(map[string]string, len(summaries))
	for _, sum := range summaries {
		if sum.ActiveRunID != "" {
			activeRunIDs[sum.UserID] = sum.ActiveRunID
		}
	}

	return s.repo.QueryMeetingTimeline(ctx, meetingID, activeRunIDs)
}

func (s *service) GetUserDashboard(ctx context.Context, meetingID, userID string) (*UserDashboardResponse, error) {
	summary, err := s.repo.FindUserSummary(ctx, meetingID, userID)
	if err != nil {
		return nil, err
	}

	timeline := []model.MinuteAudioMetric{}
	if summary.ActiveRunID != "" {
		timeline, err = s.repo.QueryUserTimeline(ctx, meetingID, userID, summary.ActiveRunID)
		if err != nil {
			return nil, err
		}
	}

	return &UserDashboardResponse{
		Summary:  summary,
		Timeline: timeline,
	}, nil
}
