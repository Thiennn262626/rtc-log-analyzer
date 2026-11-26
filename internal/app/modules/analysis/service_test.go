package analysis

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"rtc-log-analyzer/internal/model"
	"rtc-log-analyzer/pkg/logger"
)

type mockStorage struct {
	path string
}

func (m *mockStorage) EnsureBucket(context.Context, string) error              { return nil }
func (m *mockStorage) UploadFile(context.Context, string, string, string) error { return nil }
func (m *mockStorage) GetObjectStream(context.Context, string, string) (io.ReadCloser, error) {
	return os.Open(m.path)
}

type mockLogStore struct {
	mu   sync.Mutex
	logs map[string]*model.MeetingLogFile
}

func (m *mockLogStore) FindMeetingByID(context.Context, string) (*model.Meeting, error) {
	return &model.Meeting{ID: "m-1"}, nil
}
func (m *mockLogStore) FindLogFileByID(_ context.Context, id string) (*model.MeetingLogFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.logs[id]
	if !ok {
		return nil, model.ErrNotFound
	}
	cp := *f
	return &cp, nil
}
func (m *mockLogStore) ListLogFilesByMeeting(_ context.Context, meetingID string) ([]model.MeetingLogFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []model.MeetingLogFile
	for _, f := range m.logs {
		if f.MeetingID == meetingID {
			out = append(out, *f)
		}
	}
	return out, nil
}
func (m *mockLogStore) AcquireLogLock(_ context.Context, logFileID, workerID string, staleAfter time.Duration, force bool) (*model.MeetingLogFile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.logs[logFileID]
	if !ok {
		return nil, model.ErrNotFound
	}
	if f.Status == model.LogStatusProcessing && f.LockedAt != nil && time.Since(*f.LockedAt) < staleAfter {
		return nil, model.ErrAnalysisInProgress
	}
	if f.Status == model.LogStatusCompleted && !force {
		return nil, model.ErrConflict
	}
	now := time.Now()
	f.Status = model.LogStatusProcessing
	f.LockedAt = &now
	f.WorkerID = workerID
	cp := *f
	return &cp, nil
}
func (m *mockLogStore) CompleteLogAnalysis(_ context.Context, logFileID, runID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.logs[logFileID]
	f.Status = model.LogStatusCompleted
	f.ActiveRunID = runID
	f.LockedAt = nil
	return nil
}
func (m *mockLogStore) FailLogAnalysis(_ context.Context, logFileID, errMsg string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f := m.logs[logFileID]
	f.Status = model.LogStatusFailed
	f.ErrorMessage = errMsg
	f.LockedAt = nil
	return nil
}

type mockRepo struct {
	mu             sync.Mutex
	userSummaries  map[string]model.UserAudioSummary
	meetingSummary *model.MeetingDiagnosisReport
	rows           map[string][]model.MinuteAudioMetric
}

func (m *mockRepo) UpsertUserSummary(_ context.Context, s *model.UserAudioSummary) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.userSummaries[s.UserID] = *s
	return nil
}
func (m *mockRepo) FindUserSummary(_ context.Context, _, userID string) (*model.UserAudioSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.userSummaries[userID]
	if !ok {
		return nil, model.ErrNotFound
	}
	return &s, nil
}
func (m *mockRepo) ListUserSummariesByMeeting(_ context.Context, _ string) ([]model.UserAudioSummary, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.UserAudioSummary, 0, len(m.userSummaries))
	for _, v := range m.userSummaries {
		out = append(out, v)
	}
	return out, nil
}
func (m *mockRepo) UpsertMeetingSummary(_ context.Context, r *model.MeetingDiagnosisReport) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := *r
	m.meetingSummary = &cp
	return nil
}
func (m *mockRepo) FindMeetingSummary(_ context.Context, _ string) (*model.MeetingDiagnosisReport, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.meetingSummary == nil {
		return nil, model.ErrNotFound
	}
	return m.meetingSummary, nil
}
func (m *mockRepo) BatchInsertMinuteMetrics(_ context.Context, _, userID, runID string, metrics []model.MinuteAudioMetric) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows[userID+":"+runID] = metrics
	return nil
}
func (m *mockRepo) QueryUserTimeline(_ context.Context, _, userID, runID string) ([]model.MinuteAudioMetric, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.rows[userID+":"+runID], nil
}
func (m *mockRepo) QueryMeetingTimeline(context.Context, string, map[string]string) ([]model.MinuteAudioMetric, error) {
	return nil, nil
}

func TestAnalysisService_ProcessLogFile_AtomicLockAndPersist(t *testing.T) {
	now := time.Now()
	store := &mockLogStore{
		logs: map[string]*model.MeetingLogFile{
			"log-1": {
				ID:        "log-1",
				MeetingID: "m-1",
				UserID:    "u-1",
				S3Bucket:  "rtc-logs",
				S3Key:     "samples/example.log",
				Status:    model.LogStatusPending,
			},
			"log-locked": {
				ID:        "log-locked",
				MeetingID: "m-1",
				UserID:    "u-2",
				Status:    model.LogStatusProcessing,
				LockedAt:  &now,
			},
		},
	}
	repo := &mockRepo{
		userSummaries: make(map[string]model.UserAudioSummary),
		rows:          make(map[string][]model.MinuteAudioMetric),
	}
	storage := &mockStorage{path: filepath.Join("..", "..", "..", "..", "example.log")}

	svc := NewService(repo, store, storage, "worker-test", 2, 5*time.Minute, logger.ForLayer("test", "analysis", "service"))

	if _, err := svc.ProcessLogFile(context.Background(), "log-locked", false); !errors.Is(err, model.ErrAnalysisInProgress) {
		t.Fatalf("expected ErrAnalysisInProgress, got %v", err)
	}

	res, err := svc.ProcessLogFile(context.Background(), "log-1", false)
	if err != nil {
		t.Fatalf("ProcessLogFile failed: %v", err)
	}
	if res.Summary.ActiveRunID == "" {
		t.Fatalf("expected ActiveRunID to be set")
	}

	updatedFile, _ := store.FindLogFileByID(context.Background(), "log-1")
	if updatedFile.Status != model.LogStatusCompleted || updatedFile.ActiveRunID != res.Summary.ActiveRunID {
		t.Errorf("unexpected file state after analysis: %+v", updatedFile)
	}
	if repo.meetingSummary == nil || repo.meetingSummary.UserCount != 1 {
		t.Errorf("expected refreshed meeting summary with UserCount=1, got %+v", repo.meetingSummary)
	}
	if len(repo.rows["u-1:"+res.Summary.ActiveRunID]) < 2 {
		t.Errorf("expected ClickHouse timeline rows persisted")
	}
}
