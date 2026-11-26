package analysis

import (
	"context"
	"fmt"
	"os"

	"github.com/gofiber/fiber/v3"
	"rtc-log-analyzer/internal/config"
	"rtc-log-analyzer/internal/db"
	"rtc-log-analyzer/pkg/logger"
)

type Module struct {
	repo       Repository
	service    Service
	dispatcher Dispatcher
	handler    *Handler
}

func NewModule(appName string, dbMgr *db.Manager, logStore LogFileStore, cfg *config.Config) *Module {
	repo := NewRepository(dbMgr.Mongo, dbMgr.ClickHouse, logger.ForLayer(appName, "analysis", "repo"))
	return NewModuleWithDeps(appName, repo, logStore, dbMgr.MinIO, cfg)
}

func NewModuleWithDeps(
	appName string,
	repo Repository,
	logStore LogFileStore,
	storage db.ObjectStorage,
	cfg *config.Config,
) *Module {
	hostname, _ := os.Hostname()
	workerID := fmt.Sprintf("api-worker-%s", hostname)

	svc := NewService(
		repo,
		logStore,
		storage,
		workerID,
		cfg.WorkerConcurrency,
		cfg.LogLockStaleAfter,
		logger.ForLayer(appName, "analysis", "service"),
	)
	disp := NewInMemoryDispatcher(
		svc,
		logStore,
		cfg.WorkerConcurrency,
		256,
		logger.ForLayer(appName, "analysis", "worker"),
	)
	h := NewHandler(svc, disp, logger.ForLayer(appName, "analysis", "handler"))

	return &Module{
		repo:       repo,
		service:    svc,
		dispatcher: disp,
		handler:    h,
	}
}

// NewModuleWithDispatcher allows tests or future Queue implementations (Redis/RabbitMQ) to plug in directly.
func NewModuleWithDispatcher(appName string, svc Service, disp Dispatcher) *Module {
	h := NewHandler(svc, disp, logger.ForLayer(appName, "analysis", "handler"))
	return &Module{
		service:    svc,
		dispatcher: disp,
		handler:    h,
	}
}

func (m *Module) StartWorkers(ctx context.Context) {
	if m.dispatcher != nil {
		m.dispatcher.Start(ctx)
	}
}

func (m *Module) StopWorkers() {
	if m.dispatcher != nil {
		m.dispatcher.StopWait()
	}
}

func (m *Module) Register(api fiber.Router, authMw fiber.Handler) {
	RegisterRoutes(api, authMw, m.handler)
}
