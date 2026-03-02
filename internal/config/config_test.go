package config

import (
	"os"
	"sync"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		envVars map[string]string
		want    struct {
			maxMemoryBytes     int64
			maxDiskBytes       int64
			largeFileThreshold int64
			defaultTTL         time.Duration
			cleanupInterval    time.Duration
		}
	}{
		{
			name:    "default values",
			envVars: map[string]string{},
			want: struct {
				maxMemoryBytes     int64
				maxDiskBytes       int64
				largeFileThreshold int64
				defaultTTL         time.Duration
				cleanupInterval    time.Duration
			}{
				maxMemoryBytes:     500 * 1024 * 1024,
				maxDiskBytes:       10 * 1024 * 1024 * 1024,
				largeFileThreshold: 100 * 1024 * 1024,
				defaultTTL:         48 * time.Hour,
				cleanupInterval:    5 * time.Minute,
			},
		},
		{
			name: "custom values",
			envVars: map[string]string{
				"AIRPASTE_MAX_MEMORY":           "1024000000",
				"AIRPASTE_MAX_DISK":             "20000000000",
				"AIRPASTE_LARGE_FILE_THRESHOLD": "200000000",
				"AIRPASTE_DEFAULT_TTL":          "24h",
				"AIRPASTE_CLEANUP_INTERVAL":     "10m",
			},
			want: struct {
				maxMemoryBytes     int64
				maxDiskBytes       int64
				largeFileThreshold int64
				defaultTTL         time.Duration
				cleanupInterval    time.Duration
			}{
				maxMemoryBytes:     1024000000,
				maxDiskBytes:       20000000000,
				largeFileThreshold: 200000000,
				defaultTTL:         24 * time.Hour,
				cleanupInterval:    10 * time.Minute,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.envVars {
				os.Setenv(k, v)
				defer os.Unsetenv(k)
			}

			cfg := New()

			if got := cfg.MaxMemoryBytes(); got != tt.want.maxMemoryBytes {
				t.Errorf("MaxMemoryBytes() = %v, want %v", got, tt.want.maxMemoryBytes)
			}
			if got := cfg.MaxDiskBytes(); got != tt.want.maxDiskBytes {
				t.Errorf("MaxDiskBytes() = %v, want %v", got, tt.want.maxDiskBytes)
			}
			if got := cfg.LargeFileThreshold(); got != tt.want.largeFileThreshold {
				t.Errorf("LargeFileThreshold() = %v, want %v", got, tt.want.largeFileThreshold)
			}
			if got := cfg.DefaultTTL(); got != tt.want.defaultTTL {
				t.Errorf("DefaultTTL() = %v, want %v", got, tt.want.defaultTTL)
			}
			if got := cfg.CleanupInterval(); got != tt.want.cleanupInterval {
				t.Errorf("CleanupInterval() = %v, want %v", got, tt.want.cleanupInterval)
			}
		})
	}
}

func TestGlobal(t *testing.T) {
	t.Run("Global() auto-initializes if not called Init()", func(t *testing.T) {
		cfg := Global()

		if cfg == nil {
			t.Fatal("Global() returned nil")
		}

		if got := cfg.MaxMemoryBytes(); got == 0 {
			t.Errorf("MaxMemoryBytes() = %v, want non-zero", got)
		}
	})

	t.Run("multiple Global calls return same instance", func(t *testing.T) {
		cfg1 := Global()
		cfg2 := Global()

		if cfg1 != cfg2 {
			t.Error("Global() should return the same instance")
		}
	})

	t.Run("concurrent Global() calls are safe", func(t *testing.T) {
		var wg sync.WaitGroup
		results := make([]ConfigProvider, 10)

		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				results[idx] = Global()
			}(i)
		}

		wg.Wait()

		for i, cfg := range results {
			if cfg == nil {
				t.Errorf("Global() returned nil at index %d", i)
			}
		}

		firstCfg := results[0]
		for i, cfg := range results[1:] {
			if cfg != firstCfg {
				t.Errorf("Global() returned different instance at index %d", i+1)
			}
		}
	})
}
