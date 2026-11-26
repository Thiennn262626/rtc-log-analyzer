package analysis

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"rtc-log-analyzer/internal/model"
)

// Repository handles persistence of analysis summaries (MongoDB) and minute time-series metrics (ClickHouse).
type Repository interface {
	UpsertUserSummary(ctx context.Context, summary *model.UserAudioSummary) error
	FindUserSummary(ctx context.Context, meetingID, userID string) (*model.UserAudioSummary, error)
	ListUserSummariesByMeeting(ctx context.Context, meetingID string) ([]model.UserAudioSummary, error)
	UpsertMeetingSummary(ctx context.Context, report *model.MeetingDiagnosisReport) error
	FindMeetingSummary(ctx context.Context, meetingID string) (*model.MeetingDiagnosisReport, error)

	BatchInsertMinuteMetrics(ctx context.Context, meetingID, userID, runID string, metrics []model.MinuteAudioMetric) error
	QueryUserTimeline(ctx context.Context, meetingID, userID, runID string) ([]model.MinuteAudioMetric, error)
	QueryMeetingTimeline(ctx context.Context, meetingID string, activeRunIDs map[string]string) ([]model.MinuteAudioMetric, error)
}

type hybridRepo struct {
	userSummaries    *mongo.Collection
	meetingSummaries *mongo.Collection
	chConn           driver.Conn
	log              *slog.Logger
}

func NewRepository(mongoDB *mongo.Database, chConn driver.Conn, log *slog.Logger) Repository {
	return &hybridRepo{
		userSummaries:    mongoDB.Collection("user_summaries"),
		meetingSummaries: mongoDB.Collection("meeting_summaries"),
		chConn:           chConn,
		log:              log,
	}
}

func (r *hybridRepo) UpsertUserSummary(ctx context.Context, summary *model.UserAudioSummary) error {
	summary.AnalyzedAt = time.Now().UTC()
	filter := bson.M{
		"meetingId": summary.MeetingID,
		"userId":    summary.UserID,
	}
	opts := options.UpdateOne().SetUpsert(true)
	if _, err := r.userSummaries.UpdateOne(ctx, filter, bson.M{"$set": summary}, opts); err != nil {
		r.log.Error("failed to upsert user summary", "meetingId", summary.MeetingID, "userId", summary.UserID, "error", err)
		return fmt.Errorf("upsert user summary: %w", err)
	}
	return nil
}

func (r *hybridRepo) FindUserSummary(ctx context.Context, meetingID, userID string) (*model.UserAudioSummary, error) {
	var summary model.UserAudioSummary
	if err := r.userSummaries.FindOne(ctx, bson.M{"meetingId": meetingID, "userId": userID}).Decode(&summary); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("find user summary: %w", err)
	}
	return &summary, nil
}

func (r *hybridRepo) ListUserSummariesByMeeting(ctx context.Context, meetingID string) ([]model.UserAudioSummary, error) {
	opts := options.Find().SetSort(bson.D{{Key: "userId", Value: 1}})
	cursor, err := r.userSummaries.Find(ctx, bson.M{"meetingId": meetingID}, opts)
	if err != nil {
		return nil, fmt.Errorf("list user summaries: %w", err)
	}
	defer cursor.Close(ctx)

	var summaries []model.UserAudioSummary
	if err := cursor.All(ctx, &summaries); err != nil {
		return nil, fmt.Errorf("decode user summaries: %w", err)
	}
	if summaries == nil {
		summaries = []model.UserAudioSummary{}
	}
	return summaries, nil
}

func (r *hybridRepo) UpsertMeetingSummary(ctx context.Context, report *model.MeetingDiagnosisReport) error {
	report.UpdatedAt = time.Now().UTC()
	filter := bson.M{"_id": report.MeetingID}
	opts := options.UpdateOne().SetUpsert(true)
	if _, err := r.meetingSummaries.UpdateOne(ctx, filter, bson.M{"$set": report}, opts); err != nil {
		r.log.Error("failed to upsert meeting summary", "meetingId", report.MeetingID, "error", err)
		return fmt.Errorf("upsert meeting summary: %w", err)
	}
	return nil
}

func (r *hybridRepo) FindMeetingSummary(ctx context.Context, meetingID string) (*model.MeetingDiagnosisReport, error) {
	var report model.MeetingDiagnosisReport
	if err := r.meetingSummaries.FindOne(ctx, bson.M{"_id": meetingID}).Decode(&report); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("find meeting summary: %w", err)
	}
	return &report, nil
}

func (r *hybridRepo) BatchInsertMinuteMetrics(ctx context.Context, meetingID, userID, runID string, metrics []model.MinuteAudioMetric) error {
	if len(metrics) == 0 {
		return nil
	}

	batch, err := r.chConn.PrepareBatch(ctx, `
		INSERT INTO webrtc_audio_metrics_timeline (
			meeting_id, user_id, run_id,
			minute_index, bucket_timestamp_ms, sample_count, duration_seconds,
			packets_sent, packets_received, packets_lost, bytes_sent, bytes_received,
			jitter, jitter_ms, jitter_buffer_delay, jitter_buffer_emitted_count, avg_jitter_buffer_delay_ms,
			concealed_samples, silent_concealed_samples, concealment_events,
			total_samples_received, total_audio_energy, audio_level, audio_rtt_ms, max_rtt_ms,
			packet_loss_rate_pct, inbound_bitrate_kbps, outbound_bitrate_kbps,
			concealment_rate_pct, active_concealment_rate_pct, mos,
			packet_loss_score, bitrate_score, jitter_score, jitter_buffer_delay_score,
			concealment_score, audio_activity_score, rtt_score, average_score
		)
	`)
	if err != nil {
		return fmt.Errorf("prepare clickhouse batch: %w", err)
	}

	for _, m := range metrics {
		if err := batch.Append(
			meetingID, userID, runID,
			int32(m.MinuteIndex), m.BucketTimestampMs, int32(m.SampleCount), m.DurationSeconds,
			m.PacketsSent, m.PacketsReceived, m.PacketsLost, m.BytesSent, m.BytesReceived,
			m.Jitter, m.JitterMs, m.JitterBufferDelay, m.JitterBufferEmittedCount, m.AvgJitterBufferDelayMs,
			m.ConcealedSamples, m.SilentConcealedSamples, m.ConcealmentEvents,
			m.TotalSamplesReceived, m.TotalAudioEnergy, m.AudioLevel, m.AudioRTTMs, m.MaxRTTMs,
			m.PacketLossRatePct, m.InboundBitrateKbps, m.OutboundBitrateKbps,
			m.ConcealmentRatePct, m.ActiveConcealmentRatePct, m.MOS,
			m.Scores.PacketLossScore, m.Scores.BitrateScore, m.Scores.JitterScore, m.Scores.JitterBufferDelayScore,
			m.Scores.ConcealmentScore, m.Scores.AudioActivityScore, m.Scores.RTTScore, m.Scores.AverageScore,
		); err != nil {
			return fmt.Errorf("append batch row: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		r.log.Error("clickhouse batch insert failed", "meetingId", meetingID, "userId", userID, "rows", len(metrics), "error", err)
		return fmt.Errorf("send clickhouse batch: %w", err)
	}
	return nil
}

func (r *hybridRepo) QueryUserTimeline(ctx context.Context, meetingID, userID, runID string) ([]model.MinuteAudioMetric, error) {
	rows, err := r.chConn.Query(ctx, `
		SELECT
			minute_index, bucket_timestamp_ms, sample_count, duration_seconds,
			packets_sent, packets_received, packets_lost, bytes_sent, bytes_received,
			jitter, jitter_ms, jitter_buffer_delay, jitter_buffer_emitted_count, avg_jitter_buffer_delay_ms,
			concealed_samples, silent_concealed_samples, concealment_events,
			total_samples_received, total_audio_energy, audio_level, audio_rtt_ms, max_rtt_ms,
			packet_loss_rate_pct, inbound_bitrate_kbps, outbound_bitrate_kbps,
			concealment_rate_pct, active_concealment_rate_pct, mos,
			packet_loss_score, bitrate_score, jitter_score, jitter_buffer_delay_score,
			concealment_score, audio_activity_score, rtt_score, average_score
		FROM webrtc_audio_metrics_timeline
		WHERE meeting_id = ? AND user_id = ? AND run_id = ?
		ORDER BY minute_index ASC
	`, meetingID, userID, runID)
	if err != nil {
		return nil, fmt.Errorf("query user timeline: %w", err)
	}
	defer rows.Close()

	timeline := make([]model.MinuteAudioMetric, 0)
	for rows.Next() {
		var (
			m           model.MinuteAudioMetric
			minIdx      int32
			sampleCount int32
		)
		if err := rows.Scan(
			&minIdx, &m.BucketTimestampMs, &sampleCount, &m.DurationSeconds,
			&m.PacketsSent, &m.PacketsReceived, &m.PacketsLost, &m.BytesSent, &m.BytesReceived,
			&m.Jitter, &m.JitterMs, &m.JitterBufferDelay, &m.JitterBufferEmittedCount, &m.AvgJitterBufferDelayMs,
			&m.ConcealedSamples, &m.SilentConcealedSamples, &m.ConcealmentEvents,
			&m.TotalSamplesReceived, &m.TotalAudioEnergy, &m.AudioLevel, &m.AudioRTTMs, &m.MaxRTTMs,
			&m.PacketLossRatePct, &m.InboundBitrateKbps, &m.OutboundBitrateKbps,
			&m.ConcealmentRatePct, &m.ActiveConcealmentRatePct, &m.MOS,
			&m.Scores.PacketLossScore, &m.Scores.BitrateScore, &m.Scores.JitterScore, &m.Scores.JitterBufferDelayScore,
			&m.Scores.ConcealmentScore, &m.Scores.AudioActivityScore, &m.Scores.RTTScore, &m.Scores.AverageScore,
		); err != nil {
			return nil, fmt.Errorf("scan user timeline row: %w", err)
		}
		m.MinuteIndex = int(minIdx)
		m.SampleCount = int(sampleCount)
		timeline = append(timeline, m)
	}
	return timeline, rows.Err()
}

func (r *hybridRepo) QueryMeetingTimeline(ctx context.Context, meetingID string, activeRunIDs map[string]string) ([]model.MinuteAudioMetric, error) {
	if len(activeRunIDs) == 0 {
		return []model.MinuteAudioMetric{}, nil
	}

	placeholders := make([]string, 0, len(activeRunIDs))
	args := make([]any, 0, 1+len(activeRunIDs)*2)
	args = append(args, meetingID)
	for userID, runID := range activeRunIDs {
		placeholders = append(placeholders, "(?, ?)")
		args = append(args, userID, runID)
	}

	query := fmt.Sprintf(`
		SELECT
			bucket_timestamp_ms,
			sum(sample_count),
			avg(duration_seconds),
			sum(packets_sent),
			sum(packets_received),
			sum(packets_lost),
			sum(bytes_sent),
			sum(bytes_received),
			avg(jitter),
			avg(jitter_ms),
			sum(jitter_buffer_delay),
			sum(jitter_buffer_emitted_count),
			avg(avg_jitter_buffer_delay_ms),
			sum(concealed_samples),
			sum(silent_concealed_samples),
			sum(concealment_events),
			sum(total_samples_received),
			sum(total_audio_energy),
			avg(audio_level),
			avg(audio_rtt_ms),
			max(max_rtt_ms),
			avg(packet_loss_rate_pct),
			avg(inbound_bitrate_kbps),
			avg(outbound_bitrate_kbps),
			avg(concealment_rate_pct),
			avg(active_concealment_rate_pct),
			avg(mos),
			avg(packet_loss_score),
			avg(bitrate_score),
			avg(jitter_score),
			avg(jitter_buffer_delay_score),
			avg(concealment_score),
			avg(audio_activity_score),
			avg(rtt_score),
			avg(average_score)
		FROM webrtc_audio_metrics_timeline
		WHERE meeting_id = ? AND (user_id, run_id) IN (%s)
		GROUP BY bucket_timestamp_ms
		ORDER BY bucket_timestamp_ms ASC
	`, strings.Join(placeholders, ", "))

	rows, err := r.chConn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query meeting timeline: %w", err)
	}
	defer rows.Close()

	timeline := make([]model.MinuteAudioMetric, 0)
	idx := 0
	for rows.Next() {
		var (
			m           model.MinuteAudioMetric
			sampleCount int64
		)
		if err := rows.Scan(
			&m.BucketTimestampMs, &sampleCount, &m.DurationSeconds,
			&m.PacketsSent, &m.PacketsReceived, &m.PacketsLost, &m.BytesSent, &m.BytesReceived,
			&m.Jitter, &m.JitterMs, &m.JitterBufferDelay, &m.JitterBufferEmittedCount, &m.AvgJitterBufferDelayMs,
			&m.ConcealedSamples, &m.SilentConcealedSamples, &m.ConcealmentEvents,
			&m.TotalSamplesReceived, &m.TotalAudioEnergy, &m.AudioLevel, &m.AudioRTTMs, &m.MaxRTTMs,
			&m.PacketLossRatePct, &m.InboundBitrateKbps, &m.OutboundBitrateKbps,
			&m.ConcealmentRatePct, &m.ActiveConcealmentRatePct, &m.MOS,
			&m.Scores.PacketLossScore, &m.Scores.BitrateScore, &m.Scores.JitterScore, &m.Scores.JitterBufferDelayScore,
			&m.Scores.ConcealmentScore, &m.Scores.AudioActivityScore, &m.Scores.RTTScore, &m.Scores.AverageScore,
		); err != nil {
			return nil, fmt.Errorf("scan meeting timeline row: %w", err)
		}
		idx++
		m.MinuteIndex = idx
		m.SampleCount = int(sampleCount)
		timeline = append(timeline, m)
	}
	return timeline, rows.Err()
}
