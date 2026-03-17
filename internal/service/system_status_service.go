package service

import (
	"time"

	"github.com/airpaste/airpaste/internal/clipboard"
	"github.com/airpaste/airpaste/internal/config"
	"github.com/airpaste/airpaste/internal/quota"
)

// SystemStatusResponse is the flat system status per API spec §5.
// All fields are flat (no nesting) and use Unix timestamps (number).
type SystemStatusResponse struct {
	// Quota / usage
	MemoryUsageMB     float64 `json:"memory_usage_mb"`
	MemoryLimitMB     float64 `json:"memory_limit_mb"`
	DiskUsageBytes    int64   `json:"disk_usage_bytes"`
	DiskLimitBytes    int64   `json:"disk_limit_bytes"`
	// Item counts
	ItemsCount        int     `json:"items_count"`
	TextItemsCount    int     `json:"text_items_count"`
	FileItemsCount    int     `json:"file_items_count"`
	PinnedItemsCount  int     `json:"pinned_items_count"`
	BatchItemsCount   int     `json:"batch_items_count"`
	// Lifecycle
	DefaultTTLHours          float64 `json:"default_ttl_hours"`
	CleanupIntervalMinutes   float64 `json:"cleanup_interval_minutes"`
	// Upload config
	UploadChunkSizeMB        float64 `json:"upload_chunk_size_mb"`
	UploadSessionTTLMinutes  float64 `json:"upload_session_ttl_minutes"`
	MaxParallelUploads       int64   `json:"max_parallel_uploads"`
	LargeFileThresholdMB     float64 `json:"large_file_threshold_mb"`
	// Runtime
	ServerStartedAt int64 `json:"server_started_at"` // Unix timestamp
	Now             int64 `json:"now"`               // Unix timestamp
}

// SystemStatusService collects system status data from multiple sources.
type SystemStatusService struct {
	clipboardManager clipboard.ClipboardManager
	quotaManager     quota.QuotaManager
	cfg              config.ConfigProvider
	startedAt        time.Time
}

// NewSystemStatusService creates a new SystemStatusService.
func NewSystemStatusService(
	clipboardManager clipboard.ClipboardManager,
	quotaManager quota.QuotaManager,
	cfg config.ConfigProvider,
) *SystemStatusService {
	return &SystemStatusService{
		clipboardManager: clipboardManager,
		quotaManager:     quotaManager,
		cfg:              cfg,
		startedAt:        time.Now(),
	}
}

// GetStatus collects and returns the current flat system status per API spec §5.
func (s *SystemStatusService) GetStatus() (*SystemStatusResponse, error) {
	items, err := s.clipboardManager.List()
	if err != nil {
		return nil, err
	}

	var textCount, fileCount, pinnedCount int
	batchIDs := make(map[string]struct{})
	for _, item := range items {
		switch item.Type {
		case "text":
			textCount++
		default:
			fileCount++
		}
		if item.IsPinned {
			pinnedCount++
		}
		if item.BatchID != "" {
			batchIDs[item.BatchID] = struct{}{}
		}
	}

	const bytesPerMB = 1024.0 * 1024.0

	return &SystemStatusResponse{
		MemoryUsageMB:           float64(s.quotaManager.MemoryUsage()) / bytesPerMB,
		MemoryLimitMB:           float64(s.cfg.MaxMemoryBytes()) / bytesPerMB,
		DiskUsageBytes:          s.quotaManager.DiskUsage(),
		DiskLimitBytes:          s.cfg.MaxDiskBytes(),
		ItemsCount:              len(items),
		TextItemsCount:          textCount,
		FileItemsCount:          fileCount,
		PinnedItemsCount:        pinnedCount,
		BatchItemsCount:         len(batchIDs),
		DefaultTTLHours:         s.cfg.DefaultTTL().Hours(),
		CleanupIntervalMinutes:  s.cfg.CleanupInterval().Minutes(),
		UploadChunkSizeMB:       float64(s.cfg.ChunkSize()) / bytesPerMB,
		UploadSessionTTLMinutes: s.cfg.UploadSessionTTL().Minutes(),
		MaxParallelUploads:      s.cfg.MaxUploads(),
		LargeFileThresholdMB:    float64(s.cfg.LargeFileThreshold()) / bytesPerMB,
		ServerStartedAt:         s.startedAt.Unix(),
		Now:                     time.Now().Unix(),
	}, nil
}
