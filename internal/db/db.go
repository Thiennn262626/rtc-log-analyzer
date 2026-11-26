package db

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"rtc-log-analyzer/internal/config"
)

// Manager consolidates all storage & database connections (MinIO, MongoDB, ClickHouse) in one place.
type Manager struct {
	MinIO      *MinIOClient
	Mongo      *mongo.Database
	ClickHouse driver.Conn

	mongoRaw *mongo.Client
	log      *slog.Logger
}

// NewManager connects to MinIO, MongoDB, and ClickHouse and applies required indexes and migrations.
func NewManager(ctx context.Context, cfg *config.Config, log *slog.Logger) (*Manager, error) {
	minioClient, err := NewMinIOClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("db minio init: %w", err)
	}
	if err := minioClient.EnsureBucket(ctx, cfg.S3BucketName); err != nil {
		return nil, fmt.Errorf("db minio bucket: %w", err)
	}
	log.Info("connected to MinIO/S3", "endpoint", cfg.S3Endpoint, "bucket", cfg.S3BucketName)

	mongoClient, mongoDB, err := NewMongoClient(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db mongodb init: %w", err)
	}
	log.Info("connected to MongoDB", "database", cfg.MongoDatabase)

	chConn, err := NewClickHouseConn(ctx, cfg)
	if err != nil {
		_ = mongoClient.Disconnect(context.Background())
		return nil, fmt.Errorf("db clickhouse init: %w", err)
	}
	log.Info("connected to ClickHouse", "database", cfg.ClickHouseDatabase)

	return &Manager{
		MinIO:      minioClient,
		Mongo:      mongoDB,
		ClickHouse: chConn,
		mongoRaw:   mongoClient,
		log:        log,
	}, nil
}

// Close gracefully closes all database connections.
func (m *Manager) Close(ctx context.Context) {
	if m.ClickHouse != nil {
		if err := m.ClickHouse.Close(); err != nil {
			m.log.Warn("failed to close ClickHouse", "error", err)
		}
	}
	if m.mongoRaw != nil {
		if err := m.mongoRaw.Disconnect(ctx); err != nil {
			m.log.Warn("failed to close MongoDB", "error", err)
		}
	}
}
