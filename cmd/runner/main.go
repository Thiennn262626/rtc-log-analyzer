package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"rtc-log-analyzer/internal/analyzer"
	"rtc-log-analyzer/internal/config"
	minioclient "rtc-log-analyzer/internal/infrastructure/minio"
)

func main() {
	log.Println("=== RTC Log Analyzer: MinIO Streaming + Core Engine Demo ===")

	cfg := config.LoadConfig()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	s3Client, err := minioclient.NewClient(cfg)
	if err != nil {
		log.Fatalf("MinIO connect error: %v", err)
	}

	if err := s3Client.EnsureBucket(ctx, cfg.S3BucketName); err != nil {
		log.Fatalf("EnsureBucket error: %v", err)
	}

	// Ensure sample logs exist in MinIO
	sampleFiles := []struct {
		userID    string
		localPath string
		objectKey string
	}{
		{userID: "user-example", localPath: "example.log", objectKey: "samples/example.log"},
		{userID: "user-a", localPath: "a.log", objectKey: "samples/a.log"},
	}

	inputs := make([]analyzer.StreamInput, 0, len(sampleFiles))
	for _, f := range sampleFiles {
		if _, err := os.Stat(f.localPath); err == nil {
			if err := s3Client.UploadFile(ctx, cfg.S3BucketName, f.objectKey, f.localPath); err != nil {
				log.Fatalf("Upload %s error: %v", f.localPath, err)
			}
		}

		objKey := f.objectKey
		inputs = append(inputs, analyzer.StreamInput{
			UserID: f.userID,
			OpenStream: func(c context.Context) (io.ReadCloser, error) {
				return s3Client.GetObjectStream(c, cfg.S3BucketName, objKey)
			},
		})
	}

	// Run concurrent batch analysis across all user streams
	meetingReport, userResults, batchErr := analyzer.AnalyzeBatchConcurrent(ctx, "meeting-demo-001", inputs, 4)
	if batchErr != nil {
		log.Printf("Batch warning: %v\n", batchErr)
	}

	for _, res := range userResults {
		s := res.Summary
		fmt.Printf("\n==================== USER: %s ====================\n", s.UserID)
		fmt.Printf("Snapshots: %d | PeerConnections: %d | Minutes: %d\n",
			s.SnapshotCount, s.PeerConnections, s.TotalMinutes)
		fmt.Printf("MOS: %.2f / 4.5 | Overall Score: %.1f / 100\n",
			s.MOS, s.Scores.AverageScore)
		fmt.Printf("Score Breakdown -> Loss: %.1f | RTT: %.1f | Jitter: %.1f | JBDelay: %.1f | Conceal: %.1f | Bitrate: %.1f | Activity: %.1f\n",
			s.Scores.PacketLossScore, s.Scores.RTTScore, s.Scores.JitterScore,
			s.Scores.JitterBufferDelayScore, s.Scores.ConcealmentScore,
			s.Scores.BitrateScore, s.Scores.AudioActivityScore)

		fmt.Println("\n--- Timeline theo phút ---")
		for _, m := range res.Timeline {
			fmt.Printf("  Phút %2d | Pkts(R:%5d S:%5d L:%3d) | Loss:%5.2f%% | RTT:%6.1fms | Jitter:%5.2fms | In:%5.1fkbps Out:%5.1fkbps | MOS:%.2f | Score:%5.1f\n",
				m.MinuteIndex, m.PacketsReceived, m.PacketsSent, m.PacketsLost,
				m.PacketLossRatePct, m.AudioRTTMs, m.JitterMs,
				m.InboundBitrateKbps, m.OutboundBitrateKbps, m.MOS, m.Scores.AverageScore)
		}

		fmt.Println("\n--- Chẩn đoán 5 câu hỏi ---")
		for _, qa := range res.Diagnosis {
			fmt.Printf("  [%s] %s\n      -> %s\n      (%s)\n", qa.Status, qa.Question, qa.Answer, qa.Evidence)
		}
	}

	fmt.Printf("\n==================== MEETING SUMMARY: %s ====================\n", meetingReport.MeetingID)
	fmt.Printf("Users Analyzed: %d | Meeting Avg MOS: %.2f | Meeting Avg Score: %.1f/100\n",
		meetingReport.UserCount, meetingReport.AvgMOS, meetingReport.AvgScore100)
	for _, qa := range meetingReport.Diagnosis {
		fmt.Printf("  [%s] %s\n      -> %s\n      (%s)\n", qa.Status, qa.Question, qa.Answer, qa.Evidence)
	}
}
