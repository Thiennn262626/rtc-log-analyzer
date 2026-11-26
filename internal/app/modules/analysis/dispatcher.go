package analysis

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"rtc-log-analyzer/internal/model"
)

// Dispatcher decouples triggering analysis (API) from execution (WorkerPool now, Redis/RabbitMQ later).
type Dispatcher interface {
	EnqueueLogFile(ctx context.Context, logFileID string, force bool) error
	EnqueueMeeting(ctx context.Context, meetingID string, force bool) error
	Start(ctx context.Context)
	StopWait()
}

type jobKind string

const (
	jobKindLogFile jobKind = "log_file"
	jobKindMeeting jobKind = "meeting"
)

type analysisJob struct {
	kind     jobKind
	targetID string
	force    bool
}

type InMemoryDispatcher struct {
	svc      Service
	logStore LogFileStore
	jobs     chan analysisJob
	workers  int
	wg       sync.WaitGroup
	log      *slog.Logger
}

func NewInMemoryDispatcher(svc Service, logStore LogFileStore, workers, queueSize int, log *slog.Logger) *InMemoryDispatcher {
	if workers <= 0 {
		workers = 4
	}
	if queueSize <= 0 {
		queueSize = 256
	}
	return &InMemoryDispatcher{
		svc:      svc,
		logStore: logStore,
		jobs:     make(chan analysisJob, queueSize),
		workers:  workers,
		log:      log,
	}
}

func (d *InMemoryDispatcher) Start(ctx context.Context) {
	for i := 0; i < d.workers; i++ {
		d.wg.Add(1)
		go func(workerNum int) {
			defer d.wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-d.jobs:
					if !ok {
						return
					}
					d.handleJob(ctx, workerNum, job)
				}
			}
		}(i + 1)
	}
}

func (d *InMemoryDispatcher) StopWait() {
	close(d.jobs)
	d.wg.Wait()
}

func (d *InMemoryDispatcher) EnqueueLogFile(ctx context.Context, logFileID string, force bool) error {
	if _, err := d.logStore.FindLogFileByID(ctx, logFileID); err != nil {
		return err
	}
	return d.push(ctx, analysisJob{kind: jobKindLogFile, targetID: logFileID, force: force})
}

func (d *InMemoryDispatcher) EnqueueMeeting(ctx context.Context, meetingID string, force bool) error {
	if _, err := d.logStore.FindMeetingByID(ctx, meetingID); err != nil {
		return err
	}
	return d.push(ctx, analysisJob{kind: jobKindMeeting, targetID: meetingID, force: force})
}

func (d *InMemoryDispatcher) push(ctx context.Context, job analysisJob) error {
	select {
	case d.jobs <- job:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return fmt.Errorf("%w: worker queue is full", model.ErrConflict)
	}
}

func (d *InMemoryDispatcher) handleJob(parentCtx context.Context, workerNum int, job analysisJob) {
	jobCtx, cancel := context.WithTimeout(parentCtx, 5*time.Minute)
	defer cancel()

	switch job.kind {
	case jobKindLogFile:
		if _, err := d.svc.ProcessLogFile(jobCtx, job.targetID, job.force); err != nil {
			d.log.Warn("worker log file job failed", "worker", workerNum, "logFileId", job.targetID, "error", err)
		}
	case jobKindMeeting:
		if err := d.svc.ProcessMeeting(jobCtx, job.targetID, job.force); err != nil {
			d.log.Warn("worker meeting job failed", "worker", workerNum, "meetingId", job.targetID, "error", err)
		}
	}
}
