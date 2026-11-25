package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	S3Endpoint   string
	S3AccessKey  string
	S3SecretKey  string
	S3UseSSL     bool
	S3BucketName string
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	endpoint := getEnv("S3_ENDPOINT", "localhost:9000")
	accessKey := getEnv("S3_ACCESS_KEY", "minioadmin")
	secretKey := getEnv("S3_SECRET_KEY", "minioadmin")
	useSSLStr := getEnv("S3_USE_SSL", "false")
	bucketName := getEnv("S3_BUCKET_NAME", "rtc-logs")

	useSSL, _ := strconv.ParseBool(useSSLStr)

	return &Config{
		S3Endpoint:   endpoint,
		S3AccessKey:  accessKey,
		S3SecretKey:  secretKey,
		S3UseSSL:     useSSL,
		S3BucketName: bucketName,
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	log.Println("load default value")
	return defaultVal
}
