package meeting

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"rtc-log-analyzer/internal/model"
)

type Repository interface {
	CreateMeeting(ctx context.Context, meeting *model.Meeting) error
	FindMeetingByID(ctx context.Context, id string) (*model.Meeting, error)
	ListMeetings(ctx context.Context, limit, offset int64) ([]model.Meeting, int64, error)
	UpdateMeeting(ctx context.Context, meeting *model.Meeting) error
	DeleteMeeting(ctx context.Context, id string) error

	RegisterLogFile(ctx context.Context, file *model.MeetingLogFile) error
	FindLogFileByID(ctx context.Context, id string) (*model.MeetingLogFile, error)
	ListLogFilesByMeeting(ctx context.Context, meetingID string) ([]model.MeetingLogFile, error)
	AcquireLogLock(ctx context.Context, logFileID, workerID string, staleAfter time.Duration, force bool) (*model.MeetingLogFile, error)
	CompleteLogAnalysis(ctx context.Context, logFileID, runID string) error
	FailLogAnalysis(ctx context.Context, logFileID, errMsg string) error
}

type mongoRepo struct {
	meetings *mongo.Collection
	logs     *mongo.Collection
	log      *slog.Logger
}

func NewRepository(db *mongo.Database, log *slog.Logger) Repository {
	return &mongoRepo{
		meetings: db.Collection("meetings"),
		logs:     db.Collection("meeting_logs"),
		log:      log,
	}
}

func (r *mongoRepo) CreateMeeting(ctx context.Context, m *model.Meeting) error {
	now := time.Now().UTC()
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	m.CreatedAt = now
	m.UpdatedAt = now

	if _, err := r.meetings.InsertOne(ctx, m); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return model.ErrConflict
		}
		r.log.Error("failed to insert meeting", "meetingId", m.ID, "error", err)
		return fmt.Errorf("insert meeting: %w", err)
	}
	return nil
}

func (r *mongoRepo) FindMeetingByID(ctx context.Context, id string) (*model.Meeting, error) {
	var m model.Meeting
	if err := r.meetings.FindOne(ctx, bson.M{"_id": id}).Decode(&m); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrNotFound
		}
		r.log.Error("failed to find meeting", "meetingId", id, "error", err)
		return nil, fmt.Errorf("find meeting: %w", err)
	}
	return &m, nil
}

func (r *mongoRepo) ListMeetings(ctx context.Context, limit, offset int64) ([]model.Meeting, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	total, err := r.meetings.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, fmt.Errorf("count meetings: %w", err)
	}

	opts := options.Find().
		SetLimit(limit).
		SetSkip(offset).
		SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := r.meetings.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("list meetings: %w", err)
	}
	defer cursor.Close(ctx)

	var meetings []model.Meeting
	if err := cursor.All(ctx, &meetings); err != nil {
		return nil, 0, fmt.Errorf("decode meetings: %w", err)
	}
	if meetings == nil {
		meetings = []model.Meeting{}
	}
	return meetings, total, nil
}

func (r *mongoRepo) UpdateMeeting(ctx context.Context, m *model.Meeting) error {
	m.UpdatedAt = time.Now().UTC()
	res, err := r.meetings.UpdateOne(ctx, bson.M{"_id": m.ID}, bson.M{
		"$set": bson.M{
			"title":       m.Title,
			"description": m.Description,
			"startedAt":   m.StartedAt,
			"endedAt":     m.EndedAt,
			"updatedAt":   m.UpdatedAt,
		},
	})
	if err != nil {
		r.log.Error("failed to update meeting", "meetingId", m.ID, "error", err)
		return fmt.Errorf("update meeting: %w", err)
	}
	if res.MatchedCount == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *mongoRepo) DeleteMeeting(ctx context.Context, id string) error {
	res, err := r.meetings.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		r.log.Error("failed to delete meeting", "meetingId", id, "error", err)
		return fmt.Errorf("delete meeting: %w", err)
	}
	if res.DeletedCount == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *mongoRepo) RegisterLogFile(ctx context.Context, file *model.MeetingLogFile) error {
	now := time.Now().UTC()
	if file.ID == "" {
		file.ID = uuid.NewString()
	}
	if file.Status == "" {
		file.Status = model.LogStatusPending
	}
	file.CreatedAt = now
	file.UpdatedAt = now

	if _, err := r.logs.InsertOne(ctx, file); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return fmt.Errorf("%w: log file already registered for user in this meeting", model.ErrConflict)
		}
		r.log.Error("failed to register log file", "meetingId", file.MeetingID, "userId", file.UserID, "error", err)
		return fmt.Errorf("insert meeting log: %w", err)
	}
	return nil
}

func (r *mongoRepo) FindLogFileByID(ctx context.Context, id string) (*model.MeetingLogFile, error) {
	var file model.MeetingLogFile
	if err := r.logs.FindOne(ctx, bson.M{"_id": id}).Decode(&file); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("find log file: %w", err)
	}
	return &file, nil
}

func (r *mongoRepo) ListLogFilesByMeeting(ctx context.Context, meetingID string) ([]model.MeetingLogFile, error) {
	opts := options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}})
	cursor, err := r.logs.Find(ctx, bson.M{"meetingId": meetingID}, opts)
	if err != nil {
		return nil, fmt.Errorf("list meeting logs: %w", err)
	}
	defer cursor.Close(ctx)

	var files []model.MeetingLogFile
	if err := cursor.All(ctx, &files); err != nil {
		return nil, fmt.Errorf("decode meeting logs: %w", err)
	}
	if files == nil {
		files = []model.MeetingLogFile{}
	}
	return files, nil
}

// AcquireLogLock atomically transitions a log file to PROCESSING to prevent duplicate concurrent analysis.
func (r *mongoRepo) AcquireLogLock(ctx context.Context, logFileID, workerID string, staleAfter time.Duration, force bool) (*model.MeetingLogFile, error) {
	now := time.Now().UTC()
	staleCutoff := now.Add(-staleAfter)

	allowedStatuses := []model.LogStatus{model.LogStatusPending, model.LogStatusFailed}
	if force {
		allowedStatuses = append(allowedStatuses, model.LogStatusCompleted)
	}

	filter := bson.M{
		"_id": logFileID,
		"$or": []bson.M{
			{"status": bson.M{"$in": allowedStatuses}},
			{
				"status":   model.LogStatusProcessing,
				"lockedAt": bson.M{"$lt": staleCutoff},
			},
		},
	}

	update := bson.M{
		"$set": bson.M{
			"status":       model.LogStatusProcessing,
			"lockedAt":     now,
			"workerId":     workerID,
			"errorMessage": "",
			"updatedAt":    now,
		},
	}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var locked model.MeetingLogFile
	if err := r.logs.FindOneAndUpdate(ctx, filter, update, opts).Decode(&locked); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			existing, findErr := r.FindLogFileByID(ctx, logFileID)
			if findErr != nil {
				return nil, findErr
			}
			if existing.Status == model.LogStatusProcessing {
				return nil, model.ErrAnalysisInProgress
			}
			return nil, fmt.Errorf("%w: log file status is %s", model.ErrConflict, existing.Status)
		}
		return nil, fmt.Errorf("acquire log lock: %w", err)
	}
	return &locked, nil
}

func (r *mongoRepo) CompleteLogAnalysis(ctx context.Context, logFileID, runID string) error {
	now := time.Now().UTC()
	res, err := r.logs.UpdateOne(ctx, bson.M{"_id": logFileID}, bson.M{
		"$set": bson.M{
			"status":       model.LogStatusCompleted,
			"activeRunId":  runID,
			"workerId":     "",
			"errorMessage": "",
			"updatedAt":    now,
		},
		"$unset": bson.M{"lockedAt": ""},
	})
	if err != nil {
		return fmt.Errorf("complete log analysis: %w", err)
	}
	if res.MatchedCount == 0 {
		return model.ErrNotFound
	}
	return nil
}

func (r *mongoRepo) FailLogAnalysis(ctx context.Context, logFileID, errMsg string) error {
	now := time.Now().UTC()
	res, err := r.logs.UpdateOne(ctx, bson.M{"_id": logFileID}, bson.M{
		"$set": bson.M{
			"status":       model.LogStatusFailed,
			"workerId":     "",
			"errorMessage": errMsg,
			"updatedAt":    now,
		},
		"$unset": bson.M{"lockedAt": ""},
	})
	if err != nil {
		return fmt.Errorf("fail log analysis: %w", err)
	}
	if res.MatchedCount == 0 {
		return model.ErrNotFound
	}
	return nil
}
