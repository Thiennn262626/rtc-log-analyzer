package minio

import (
	"context"
	"fmt"
	"io"
	"log"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"rtc-log-analyzer/internal/config"
)

// Client wraps minio-go client for bucket management, upload, and streaming downloads.
type Client struct {
	raw *minio.Client
}

// NewClient initializes a MinIO/S3 compatible client from config.
func NewClient(cfg *config.Config) (*Client, error) {
	c, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: cfg.S3UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize MinIO client: %w", err)
	}
	return &Client{raw: c}, nil
}

// EnsureBucket checks whether the target bucket exists and creates it if missing.
func (c *Client) EnsureBucket(ctx context.Context, bucketName string) error {
	exists, err := c.raw.BucketExists(ctx, bucketName)
	if err != nil {
		return fmt.Errorf("check bucket exists: %w", err)
	}
	if !exists {
		if err := c.raw.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{}); err != nil {
			return fmt.Errorf("make bucket %s: %w", bucketName, err)
		}
		log.Printf("Bucket '%s' created.\n", bucketName)
	}
	return nil
}

// UploadFile pushes a local file to S3/MinIO.
func (c *Client) UploadFile(ctx context.Context, bucketName, objectName, filePath string) error {
	info, err := c.raw.FPutObject(ctx, bucketName, objectName, filePath, minio.PutObjectOptions{
		ContentType: "application/json",
	})
	if err != nil {
		return fmt.Errorf("upload %s: %w", filePath, err)
	}
	log.Printf("Uploaded %s -> s3://%s/%s (%d bytes)\n", filePath, bucketName, objectName, info.Size)
	return nil
}

// GetObjectStream opens a streaming io.ReadCloser to an object in S3/MinIO.
func (c *Client) GetObjectStream(ctx context.Context, bucketName, objectName string) (io.ReadCloser, error) {
	obj, err := c.raw.GetObject(ctx, bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get object %s: %w", objectName, err)
	}
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		return nil, fmt.Errorf("stat object %s: %w", objectName, err)
	}
	return obj, nil
}
