package config

import (
	"os"
	"strconv"
	"sync"
	"time"
)

var (
	globalProvider ConfigProvider
	once           sync.Once
)

type Config struct {
	MaxMemoryBytes     int64
	MaxDiskBytes       int64
	LargeFileThreshold int64
	DefaultTTL         time.Duration
	CleanupInterval    time.Duration

	ChunkSize        int64
	UploadSessionTTL time.Duration
	MaxUploads       int64
}

type ConfigProvider interface {
	MaxMemoryBytes() int64
	MaxDiskBytes() int64
	LargeFileThreshold() int64
	DefaultTTL() time.Duration
	CleanupInterval() time.Duration

	ChunkSize() int64
	UploadSessionTTL() time.Duration
	MaxUploads() int64
}

type configProvider struct {
	config *Config
}

func New() ConfigProvider {
	cfg := &Config{
		MaxMemoryBytes:     getEnvAsInt64("AIRPASTE_MAX_MEMORY", 500*1024*1024),
		MaxDiskBytes:       getEnvAsInt64("AIRPASTE_MAX_DISK", 10*1024*1024*1024),
		LargeFileThreshold: getEnvAsInt64("AIRPASTE_LARGE_FILE_THRESHOLD", 100*1024*1024),
		DefaultTTL:         getEnvAsDuration("AIRPASTE_DEFAULT_TTL", 48*time.Hour),
		CleanupInterval:    getEnvAsDuration("AIRPASTE_CLEANUP_INTERVAL", 5*time.Minute),

		ChunkSize:        getEnvAsInt64("AIRPASTE_CHUNK_SIZE", 16*1024*1024),
		UploadSessionTTL: getEnvAsDuration("AIRPASTE_UPLOAD_SESSION_TTL", 10*time.Minute),
		MaxUploads:       getEnvAsInt64("AIRPASTE_MAX_UPLOADS", 1),
	}

	return &configProvider{config: cfg}
}

func Global() ConfigProvider {
	once.Do(func() {
		globalProvider = New()
	})
	return globalProvider
}

func (p *configProvider) MaxMemoryBytes() int64 {
	return p.config.MaxMemoryBytes
}

func (p *configProvider) MaxDiskBytes() int64 {
	return p.config.MaxDiskBytes
}

func (p *configProvider) LargeFileThreshold() int64 {
	return p.config.LargeFileThreshold
}

func (p *configProvider) DefaultTTL() time.Duration {
	return p.config.DefaultTTL
}

func (p *configProvider) CleanupInterval() time.Duration {
	return p.config.CleanupInterval
}

func (p *configProvider) ChunkSize() int64 {
	return p.config.ChunkSize
}

func (p *configProvider) UploadSessionTTL() time.Duration {
	return p.config.UploadSessionTTL
}

func (p *configProvider) MaxUploads() int64 {
	return p.config.MaxUploads
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
