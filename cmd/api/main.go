package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rtc-log-analyzer/internal/app"
	"rtc-log-analyzer/internal/config"
	"rtc-log-analyzer/internal/db"
	"rtc-log-analyzer/pkg/logger"
)

func main() {
	cfg := config.LoadConfig()
	logger.Init(cfg.AppEnv)
	bootLog := logger.ForLayer(logger.DefaultAppName, "main", "bootstrap")

	rootCtx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()

	dbMgr, err := db.NewManager(rootCtx, cfg, logger.ForLayer(logger.DefaultAppName, "db", "init"))
	if err != nil {
		bootLog.Error("failed to initialize database manager", "error", err)
		os.Exit(1)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		dbMgr.Close(closeCtx)
	}()

	application := app.New(cfg, dbMgr)

	workerCtx, cancelWorkers := context.WithCancel(context.Background())
	application.StartWorkers(workerCtx)

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- application.Listen(":"+cfg.Port, cfg.AppEnv == "production")
	}()

	select {
	case err := <-serverErrCh:
		if err != nil {
			bootLog.Error("HTTP server error", "error", err)
		}
	case <-rootCtx.Done():
		bootLog.Info("received shutdown signal")
	}

	cancelWorkers()
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	if err := application.Shutdown(shutdownCtx); err != nil {
		bootLog.Error("shutdown failed", "error", err)
	}
	bootLog.Info("application stopped cleanly")
}
