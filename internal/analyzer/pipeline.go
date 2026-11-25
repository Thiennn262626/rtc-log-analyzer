package analyzer

import (
	"context"
	"fmt"
	"io"
	"sync"

	"rtc-log-analyzer/internal/domain"
	"rtc-log-analyzer/internal/parser"
)

// StreamInput defines a single user's WebRTC log stream to be analyzed concurrently.
type StreamInput struct {
	UserID     string
	OpenStream func(ctx context.Context) (io.ReadCloser, error)
}

// AnalyzeLogStream parses a single WebRTC log stream line-by-line and produces minute timelines, scores, MOS, and diagnosis.
func AnalyzeLogStream(ctx context.Context, meetingID, userID string, r io.Reader) (*domain.UserAnalysisResult, error) {
	streamParser := parser.NewStreamParser()
	agg := NewAggregator()

	err := streamParser.ParseStream(ctx, r, func(report parser.SnapshotReport) error {
		agg.AddSnapshot(report)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse stream failed for user %s: %w", userID, err)
	}

	timeline, summary := agg.Finalize(meetingID, userID)
	diagnosis := DiagnoseUser(summary, timeline)

	return &domain.UserAnalysisResult{
		Summary:   summary,
		Timeline:  timeline,
		Diagnosis: diagnosis,
	}, nil
}

// AnalyzeBatchConcurrent processes multiple users' log streams concurrently using a bounded goroutine worker pool.
func AnalyzeBatchConcurrent(
	ctx context.Context,
	meetingID string,
	inputs []StreamInput,
	maxConcurrency int,
) (domain.MeetingDiagnosisReport, []domain.UserAnalysisResult, error) {
	if maxConcurrency <= 0 {
		maxConcurrency = 5
	}

	results := make([]domain.UserAnalysisResult, len(inputs))
	errs := make([]error, len(inputs))

	sem := make(chan struct{}, maxConcurrency)
	var wg sync.WaitGroup

	for i, input := range inputs {
		wg.Add(1)
		go func(idx int, in StreamInput) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				errs[idx] = ctx.Err()
				return
			}

			stream, err := in.OpenStream(ctx)
			if err != nil {
				errs[idx] = fmt.Errorf("open stream for user %s: %w", in.UserID, err)
				return
			}
			defer stream.Close()

			res, err := AnalyzeLogStream(ctx, meetingID, in.UserID, stream)
			if err != nil {
				errs[idx] = err
				return
			}
			results[idx] = *res
		}(i, input)
	}

	wg.Wait()

	validResults := make([]domain.UserAnalysisResult, 0, len(inputs))
	var firstErr error
	for i, err := range errs {
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		validResults = append(validResults, results[i])
	}

	if len(validResults) == 0 && firstErr != nil {
		return domain.MeetingDiagnosisReport{}, nil, firstErr
	}

	meetingReport := DiagnoseMeeting(meetingID, validResults)
	return meetingReport, validResults, firstErr
}
