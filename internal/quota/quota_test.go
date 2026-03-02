package quota

import (
	"errors"
	"sync"
	"testing"
)

func TestNewQuota(t *testing.T) {
	t.Run("valid parameters", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 5)
		if err != nil {
			t.Fatalf("NewQuota() error = %v, want nil", err)
		}
		if q == nil {
			t.Fatal("NewQuota() returned nil")
		}
	})

	t.Run("negative max uploads", func(t *testing.T) {
		_, err := NewQuota(1000, 10000, -1)
		if err == nil {
			t.Error("Expected error for negative max uploads, got nil")
		}
		if !errors.Is(err, ErrInvalidMaxUploads) {
			t.Errorf("Expected ErrInvalidMaxUploads, got %v", err)
		}
	})

	t.Run("zero max uploads", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 0)
		if err != nil {
			t.Fatalf("NewQuota() error = %v, want nil", err)
		}
		if q == nil {
			t.Fatal("NewQuota() returned nil")
		}
	})

	t.Run("negative max memory bytes", func(t *testing.T) {
		_, err := NewQuota(-1000, 10000, 5)
		if err == nil {
			t.Error("Expected error for negative max memory bytes, got nil")
		}
		if !errors.Is(err, ErrInvalidSize) {
			t.Errorf("Expected ErrInvalidSize, got %v", err)
		}
	})

	t.Run("negative max disk bytes", func(t *testing.T) {
		_, err := NewQuota(1000, -10000, 5)
		if err == nil {
			t.Error("Expected error for negative max disk bytes, got nil")
		}
		if !errors.Is(err, ErrInvalidSize) {
			t.Errorf("Expected ErrInvalidSize, got %v", err)
		}
	})
}

func TestQuota_CanAllocateMemory(t *testing.T) {
	q, err := NewQuota(1000, 10000, 1)
	if err != nil {
		t.Fatalf("NewQuota() error = %v", err)
	}

	tests := []struct {
		name string
		size int64
		want bool
	}{
		{"within limit", 500, true},
		{"exactly limit", 1000, true},
		{"exceeds limit", 1001, false},
		{"negative size", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := q.CanAllocateMemory(tt.size); got != tt.want {
				t.Errorf("CanAllocateMemory() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuota_CanAllocateDisk(t *testing.T) {
	q, err := NewQuota(1000, 10000, 1)
	if err != nil {
		t.Fatalf("NewQuota() error = %v", err)
	}

	tests := []struct {
		name string
		size int64
		want bool
	}{
		{"within limit", 5000, true},
		{"exactly limit", 10000, true},
		{"exceeds limit", 10001, false},
		{"negative size", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := q.CanAllocateDisk(tt.size); got != tt.want {
				t.Errorf("CanAllocateDisk() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuota_ReserveMemory(t *testing.T) {
	t.Run("successful reservation", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveMemory(500)
		if err != nil {
			t.Errorf("ReserveMemory() error = %v, want nil", err)
		}

		if got := q.MemoryUsage(); got != 500 {
			t.Errorf("MemoryUsage() = %v, want 500", got)
		}
	})

	t.Run("exceeds limit", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveMemory(500)
		if err != nil {
			t.Fatalf("First reservation failed: %v", err)
		}

		err = q.ReserveMemory(501)
		if err == nil {
			t.Error("Expected error when exceeding limit, got nil")
		}

		if !errors.Is(err, ErrMemoryQuotaExceeded) {
			t.Errorf("Expected ErrMemoryQuotaExceeded, got %v", err)
		}

		if got := q.MemoryUsage(); got != 500 {
			t.Errorf("MemoryUsage() = %v, want 500 (should not change after failed reservation)", got)
		}
	})

	t.Run("negative size", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveMemory(-100)
		if err == nil {
			t.Error("Expected error for negative size, got nil")
		}

		if !errors.Is(err, ErrInvalidSize) {
			t.Errorf("Expected ErrInvalidSize, got %v", err)
		}
	})

	t.Run("exact limit", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveMemory(1000)
		if err != nil {
			t.Errorf("ReserveMemory() error = %v, want nil", err)
		}

		if got := q.MemoryUsage(); got != 1000 {
			t.Errorf("MemoryUsage() = %v, want 1000", got)
		}
	})
}

func TestQuota_ReserveDisk(t *testing.T) {
	t.Run("successful reservation", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveDisk(5000)
		if err != nil {
			t.Errorf("ReserveDisk() error = %v, want nil", err)
		}

		if got := q.DiskUsage(); got != 5000 {
			t.Errorf("DiskUsage() = %v, want 5000", got)
		}
	})

	t.Run("exceeds limit", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveDisk(5000)
		if err != nil {
			t.Fatalf("First reservation failed: %v", err)
		}

		err = q.ReserveDisk(5001)
		if err == nil {
			t.Error("Expected error when exceeding limit, got nil")
		}

		if !errors.Is(err, ErrDiskQuotaExceeded) {
			t.Errorf("Expected ErrDiskQuotaExceeded, got %v", err)
		}

		if got := q.DiskUsage(); got != 5000 {
			t.Errorf("DiskUsage() = %v, want 5000 (should not change after failed reservation)", got)
		}
	})

	t.Run("negative size", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 1)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.ReserveDisk(-100)
		if err == nil {
			t.Error("Expected error for negative size, got nil")
		}

		if !errors.Is(err, ErrInvalidSize) {
			t.Errorf("Expected ErrInvalidSize, got %v", err)
		}
	})
}

func TestQuota_ReleaseMemory(t *testing.T) {
	q, err := NewQuota(1000, 10000, 1)
	if err != nil {
		t.Fatalf("NewQuota() error = %v", err)
	}

	q.ReserveMemory(500)
	q.ReleaseMemory(300)

	if got := q.MemoryUsage(); got != 200 {
		t.Errorf("MemoryUsage() = %v, want 200", got)
	}

	q.ReleaseMemory(300)
	if got := q.MemoryUsage(); got != 0 {
		t.Errorf("MemoryUsage() = %v, want 0 after releasing more than reserved", got)
	}

	q.ReleaseMemory(-100)
	if got := q.MemoryUsage(); got != 0 {
		t.Errorf("MemoryUsage() = %v, want 0 after negative release", got)
	}
}

func TestQuota_ReleaseDisk(t *testing.T) {
	q, err := NewQuota(1000, 10000, 1)
	if err != nil {
		t.Fatalf("NewQuota() error = %v", err)
	}

	q.ReserveDisk(5000)
	q.ReleaseDisk(3000)

	if got := q.DiskUsage(); got != 2000 {
		t.Errorf("DiskUsage() = %v, want 2000", got)
	}

	q.ReleaseDisk(3000)
	if got := q.DiskUsage(); got != 0 {
		t.Errorf("DiskUsage() = %v, want 0 after releasing more than reserved", got)
	}

	q.ReleaseDisk(-100)
	if got := q.DiskUsage(); got != 0 {
		t.Errorf("DiskUsage() = %v, want 0 after negative release", got)
	}
}

func TestQuota_ConcurrentAccess(t *testing.T) {
	q, err := NewQuota(10000, 100000, 10)
	if err != nil {
		t.Fatalf("NewQuota() error = %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := q.ReserveMemory(10); err == nil {
				q.MemoryUsage()
				q.ReleaseMemory(10)
			}
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := q.ReserveDisk(100); err == nil {
				q.DiskUsage()
				q.ReleaseDisk(100)
			}
		}()
	}

	wg.Wait()

	if got := q.MemoryUsage(); got != 0 {
		t.Errorf("MemoryUsage() = %v, want 0 after all releases", got)
	}
	if got := q.DiskUsage(); got != 0 {
		t.Errorf("DiskUsage() = %v, want 0 after all releases", got)
	}
}

func TestQuota_TryStartUpload(t *testing.T) {
	t.Run("can start upload within limit", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 3)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		err = q.TryStartUpload()
		if err != nil {
			t.Errorf("TryStartUpload() error = %v, want nil", err)
		}

		if got := q.ActiveUploads(); got != 1 {
			t.Errorf("ActiveUploads() = %v, want 1", got)
		}

		err = q.TryStartUpload()
		if err != nil {
			t.Errorf("TryStartUpload() error = %v, want nil", err)
		}
	})

	t.Run("cannot start upload when at limit", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 2)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		q.TryStartUpload()
		q.TryStartUpload()

		err = q.TryStartUpload()
		if err == nil {
			t.Error("Expected error when at limit, got nil")
		}

		if !errors.Is(err, ErrUploadLimitExceeded) {
			t.Errorf("Expected ErrUploadLimitExceeded, got %v", err)
		}

		if got := q.ActiveUploads(); got != 2 {
			t.Errorf("ActiveUploads() = %v, want 2", got)
		}
	})

	t.Run("finish upload decrements count", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 2)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		q.TryStartUpload()
		q.TryStartUpload()
		q.FinishUpload()

		if got := q.ActiveUploads(); got != 1 {
			t.Errorf("ActiveUploads() = %v, want 1", got)
		}

		err = q.TryStartUpload()
		if err != nil {
			t.Errorf("TryStartUpload() error = %v, want nil", err)
		}
	})

	t.Run("finish more than started does not go negative", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 2)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		q.TryStartUpload()
		q.FinishUpload()
		q.FinishUpload()
		q.FinishUpload()

		if got := q.ActiveUploads(); got != 0 {
			t.Errorf("ActiveUploads() = %v, want 0", got)
		}
	})

	t.Run("TryStartUpload rejects when at limit", func(t *testing.T) {
		q, err := NewQuota(1000, 10000, 3)
		if err != nil {
			t.Fatalf("NewQuota() error = %v", err)
		}

		for i := 0; i < 3; i++ {
			if err := q.TryStartUpload(); err != nil {
				t.Fatalf("TryStartUpload() failed at iteration %d: %v", i, err)
			}
		}

		if got := q.ActiveUploads(); got != 3 {
			t.Errorf("ActiveUploads() = %v, want 3", got)
		}

		err = q.TryStartUpload()
		if err == nil {
			t.Error("Expected error when trying to start upload at limit, got nil")
		}

		if !errors.Is(err, ErrUploadLimitExceeded) {
			t.Errorf("Expected ErrUploadLimitExceeded, got %v", err)
		}

		if got := q.ActiveUploads(); got != 3 {
			t.Errorf("ActiveUploads() should remain 3 after failed TryStartUpload, got %d", got)
		}
	})
}

func TestQuota_ErrorMessages(t *testing.T) {
	q, err := NewQuota(1000, 10000, 1)
	if err != nil {
		t.Fatalf("NewQuota() error = %v", err)
	}

	t.Run("memory quota exceeded error message", func(t *testing.T) {
		q.ReserveMemory(500)
		err := q.ReserveMemory(501)

		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		errStr := err.Error()
		expected := "memory quota exceeded: current=500, requested=501, limit=1000"
		if errStr != expected {
			t.Errorf("Error message = %v, want %v", errStr, expected)
		}
	})

	t.Run("disk quota exceeded error message", func(t *testing.T) {
		q.ReserveDisk(5000)
		err := q.ReserveDisk(5001)

		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		errStr := err.Error()
		expected := "disk quota exceeded: current=5000, requested=5001, limit=10000"
		if errStr != expected {
			t.Errorf("Error message = %v, want %v", errStr, expected)
		}
	})

	t.Run("upload limit exceeded error message", func(t *testing.T) {
		q.TryStartUpload()

		err := q.TryStartUpload()
		if err == nil {
			t.Fatal("Expected error, got nil")
		}

		errStr := err.Error()
		expected := "upload limit exceeded: current=1, limit=1"
		if errStr != expected {
			t.Errorf("Error message = %v, want %v", errStr, expected)
		}
	})
}
