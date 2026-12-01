package config

import (
	"os"
)

type Config struct {
	AppEnv         string
	HTTPAddr       string
	DatabaseURL    string
	NatsURL        string
	NatsStream     string
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
	MinioUseSSL    string
	MinioBucket    string
	JWTSecret      string
	IssuerSecret   string
	ModelPath      string
}

func Load() Config {
	return Config{
		AppEnv:         readStringEnv("APP_ENV", "local"),
		HTTPAddr:       readStringEnv("HTTP_PORT", ":8080"),
		DatabaseURL:    readStringEnv("DATABASE_URL", ""),
		NatsURL:        readStringEnv("NATS_URL", "nats://localhost:4222"),
		NatsStream:     readStringEnv("NATS_STREAM", "QUALITY_INSPECTION"),
		MinioEndpoint:  readStringEnv("MINIO_ENDPOINT", "localhost:9000"),
		MinioAccessKey: readStringEnv("MINIO_ACCESS_KEY", ""),
		MinioSecretKey: readStringEnv("MINIO_SECRET_KEY", ""),
		MinioUseSSL:    readStringEnv("MINIO_USE_SSL", "false"),
		MinioBucket:    readStringEnv("MINIO_BUCKET", "quality-inspections"),
		JWTSecret:      readStringEnv("JWT_SECRET", ""),
		IssuerSecret:   readStringEnv("ISSUER_SECRET", ""),
		ModelPath:      readStringEnv("MODEL_PATH", "/app/models/surface-defect-detector.pt"),
	}
}

func readStringEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
