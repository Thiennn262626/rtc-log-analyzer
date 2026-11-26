package analyzer

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAnalyzeExampleLogFile(t *testing.T) {
	logPath := filepath.Join("..", "..", "..", "example.log")
	f, err := os.Open(logPath)
	if err != nil {
		t.Fatalf("failed to open %s: %v", logPath, err)
	}
	defer f.Close()

	res, err := AnalyzeLogStream(context.Background(), "meeting-test", "user-example", f)
	if err != nil {
		t.Fatalf("AnalyzeLogStream failed: %v", err)
	}

	if res.Summary.SnapshotCount != 9 {
		t.Fatalf("expected 9 valid snapshots in example.log, got %d", res.Summary.SnapshotCount)
	}
	if res.Summary.PeerConnections != 2 {
		t.Fatalf("expected 2 distinct peerConnections, got %d", res.Summary.PeerConnections)
	}
	if len(res.Timeline) < 2 {
		t.Fatalf("expected at least 2 minute buckets, got %d", len(res.Timeline))
	}

	// Cumulative totals across both peerConnections:
	// pc1 (b0713834): recv=52, sent=80
	// pc2 (e65e2bf6): recv=5827, sent=5895
	if res.Summary.TotalPacketsReceived != 5879 {
		t.Errorf("expected TotalPacketsReceived=5879, got %d", res.Summary.TotalPacketsReceived)
	}
	if res.Summary.TotalPacketsSent != 5975 {
		t.Errorf("expected TotalPacketsSent=5975, got %d", res.Summary.TotalPacketsSent)
	}
	if res.Summary.MOS < 3.0 || res.Summary.MOS > 4.5 {
		t.Errorf("unexpected MOS out of realistic bounds: %.2f", res.Summary.MOS)
	}
	if len(res.Diagnosis) != 5 {
		t.Errorf("expected 5 diagnostic Q&As, got %d", len(res.Diagnosis))
	}
	if res.Timeline[2].MaxRTTMs != 185.0 {
		t.Errorf("expected minute 3 MaxRTTMs=185.0, got %.2f", res.Timeline[2].MaxRTTMs)
	}
	if !strings.Contains(res.Diagnosis[2].Answer, "phút 3") {
		t.Errorf("expected RTT diagnosis to cite phút 3, got: %s", res.Diagnosis[2].Answer)
	}
}

func TestAnalyzeEmptyOrTruncatedStream(t *testing.T) {
	res, err := AnalyzeLogStream(context.Background(), "meeting-empty", "user-empty", strings.NewReader(`{"systemInformation":{}}`+"\n"+`{"truncated":`))
	if err != nil {
		t.Fatalf("expected graceful skip on malformed line, got error: %v", err)
	}
	if res.Summary.SnapshotCount != 0 {
		t.Errorf("expected SnapshotCount=0, got %d", res.Summary.SnapshotCount)
	}
	if res.Summary.MOS != 0 || res.Summary.Scores.AverageScore != 0 {
		t.Errorf("expected zero MOS and Score on empty stream, got MOS=%.2f Score=%.2f", res.Summary.MOS, res.Summary.Scores.AverageScore)
	}
	if res.Diagnosis[0].Status != "critical" {
		t.Errorf("expected overall diagnosis status critical for empty log, got %s", res.Diagnosis[0].Status)
	}
}

func TestCalculateMOSBounds(t *testing.T) {
	excellent := CalculateMOS(10, 1, 0)
	if excellent < 4.3 || excellent > 4.5 {
		t.Errorf("expected excellent MOS ~4.4, got %.2f", excellent)
	}

	poor := CalculateMOS(450, 80, 12)
	if poor >= 2.8 {
		t.Errorf("expected poor MOS < 2.8 under high RTT and loss, got %.2f", poor)
	}
}

func TestAnalyzeBatchConcurrent(t *testing.T) {
	sampleLine := `{"pcId":"pc-1","ts":1700000000000,"stats":[{"type":"candidate-pair","nominated":true,"state":"succeeded","currentRoundTripTime":0.02},{"type":"inbound-rtp","kind":"audio","ssrc":111,"packetsReceived":1000,"packetsLost":5,"bytesReceived":64000,"jitter":0.004,"jitterBufferDelay":50,"jitterBufferEmittedCount":1000,"concealedSamples":10,"silentConcealedSamples":0,"concealmentEvents":1,"audioLevel":0.1,"totalSamplesReceived":480000,"totalAudioEnergy":0.5},{"type":"outbound-rtp","kind":"audio","ssrc":222,"packetsSent":1000,"bytesSent":32000}]}` + "\n"

	inputs := []StreamInput{
		{
			UserID: "user-1",
			OpenStream: func(ctx context.Context) (io.ReadCloser, error) {
				return io.NopCloser(strings.NewReader(sampleLine)), nil
			},
		},
		{
			UserID: "user-2",
			OpenStream: func(ctx context.Context) (io.ReadCloser, error) {
				return io.NopCloser(strings.NewReader(sampleLine)), nil
			},
		},
	}

	meetingReport, userResults, err := AnalyzeBatchConcurrent(context.Background(), "meeting-batch", inputs, 2)
	if err != nil {
		t.Fatalf("AnalyzeBatchConcurrent returned error: %v", err)
	}
	if meetingReport.UserCount != 2 || len(userResults) != 2 {
		t.Fatalf("expected 2 user results, got report.UserCount=%d, len=%d", meetingReport.UserCount, len(userResults))
	}
	if meetingReport.AvgMOS < 4.0 {
		t.Errorf("expected high AvgMOS >= 4.0, got %.2f", meetingReport.AvgMOS)
	}
}
