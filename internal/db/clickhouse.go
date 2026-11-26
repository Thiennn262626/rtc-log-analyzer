package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	ch "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"rtc-log-analyzer/internal/config"
	"rtc-log-analyzer/migrations"
)

func NewClickHouseConn(ctx context.Context, cfg *config.Config) (driver.Conn, error) {
	bootstrapConn, err := ch.Open(&ch.Options{
		Addr: []string{cfg.ClickHouseAddr},
		Auth: ch.Auth{
			Database: "default",
			Username: cfg.ClickHouseUsername,
			Password: cfg.ClickHousePassword,
		},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("clickhouse bootstrap open: %w", err)
	}

	if err := bootstrapConn.Ping(ctx); err != nil {
		_ = bootstrapConn.Close()
		return nil, fmt.Errorf("clickhouse bootstrap ping: %w", err)
	}

	createDBSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", strings.ReplaceAll(cfg.ClickHouseDatabase, "`", ""))
	if err := bootstrapConn.Exec(ctx, createDBSQL); err != nil {
		_ = bootstrapConn.Close()
		return nil, fmt.Errorf("clickhouse create database: %w", err)
	}
	_ = bootstrapConn.Close()

	conn, err := ch.Open(&ch.Options{
		Addr: []string{cfg.ClickHouseAddr},
		Auth: ch.Auth{
			Database: cfg.ClickHouseDatabase,
			Username: cfg.ClickHouseUsername,
			Password: cfg.ClickHousePassword,
		},
		DialTimeout:     5 * time.Second,
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
	})
	if err != nil {
		return nil, fmt.Errorf("clickhouse open db: %w", err)
	}

	if err := conn.Ping(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("clickhouse ping db: %w", err)
	}

	rawSQL, err := migrations.ClickHouseFS.ReadFile("clickhouse/001_create_audio_metrics.sql")
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("read clickhouse migration: %w", err)
	}
	if err := conn.Exec(ctx, string(rawSQL)); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("exec clickhouse migration: %w", err)
	}

	return conn, nil
}
