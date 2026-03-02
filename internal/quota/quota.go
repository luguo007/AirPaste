package quota

import (
	"errors"
	"fmt"
	"log"
	"math"
	"sync"
)

var (
	ErrMemoryQuotaExceeded = errors.New("memory quota exceeded")
	ErrDiskQuotaExceeded   = errors.New("disk quota exceeded")
	ErrInvalidSize         = errors.New("size must be non-negative")
	ErrUploadLimitExceeded = errors.New("upload limit exceeded")
	ErrInvalidMaxUploads   = errors.New("max uploads must be non-negative")
)

type QuotaManager interface {
	CanAllocateMemory(size int64) bool
	CanAllocateDisk(size int64) bool

	ReserveMemory(size int64) error
	ReleaseMemory(size int64)

	ReserveDisk(size int64) error
	ReleaseDisk(size int64)

	MemoryUsage() int64
	DiskUsage() int64

	TryStartUpload() error
	FinishUpload()
	ActiveUploads() int
}

type Quota struct {
	MaxMemoryBytes int64
	MaxDiskBytes   int64
	MaxUploads     int

	currentMemoryUsage int64
	currentDiskUsage   int64
	activeUploads      int

	mu sync.RWMutex
}

func NewQuota(maxMemoryBytes, maxDiskBytes, maxUploads int64) (*Quota, error) {
	if maxMemoryBytes < 0 {
		return nil, ErrInvalidSize
	}
	if maxDiskBytes < 0 {
		return nil, ErrInvalidSize
	}
	if maxUploads < 0 {
		return nil, ErrInvalidMaxUploads
	}
	if maxUploads > int64(math.MaxInt) {
		return nil, fmt.Errorf("%w: maxUploads exceeds maximum int value", ErrInvalidMaxUploads)
	}

	return &Quota{
		MaxMemoryBytes: maxMemoryBytes,
		MaxDiskBytes:   maxDiskBytes,
		MaxUploads:     int(maxUploads),
	}, nil
}

func (q *Quota) CanAllocateMemory(size int64) bool {
	if size < 0 {
		return false
	}
	q.mu.RLock()
	defer q.mu.RUnlock()

	return q.currentMemoryUsage+size <= q.MaxMemoryBytes
}

func (q *Quota) CanAllocateDisk(size int64) bool {
	if size < 0 {
		return false
	}
	q.mu.RLock()
	defer q.mu.RUnlock()

	return q.currentDiskUsage+size <= q.MaxDiskBytes
}

func (q *Quota) ReserveMemory(size int64) error {
	if size < 0 {
		return ErrInvalidSize
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.currentMemoryUsage+size > q.MaxMemoryBytes {
		log.Printf("WARN: Memory quota exceeded - current=%d, requested=%d, limit=%d",
			q.currentMemoryUsage, size, q.MaxMemoryBytes)
		return fmt.Errorf("%w: current=%d, requested=%d, limit=%d",
			ErrMemoryQuotaExceeded, q.currentMemoryUsage, size, q.MaxMemoryBytes)
	}

	q.currentMemoryUsage += size
	return nil
}

func (q *Quota) ReleaseMemory(size int64) {
	if size < 0 {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	q.currentMemoryUsage -= size
	if q.currentMemoryUsage < 0 {
		q.currentMemoryUsage = 0
	}
}

func (q *Quota) ReserveDisk(size int64) error {
	if size < 0 {
		return ErrInvalidSize
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.currentDiskUsage+size > q.MaxDiskBytes {
		log.Printf("WARN: Disk quota exceeded - current=%d, requested=%d, limit=%d",
			q.currentDiskUsage, size, q.MaxDiskBytes)
		return fmt.Errorf("%w: current=%d, requested=%d, limit=%d",
			ErrDiskQuotaExceeded, q.currentDiskUsage, size, q.MaxDiskBytes)
	}

	q.currentDiskUsage += size
	return nil
}

func (q *Quota) ReleaseDisk(size int64) {
	if size < 0 {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	q.currentDiskUsage -= size
	if q.currentDiskUsage < 0 {
		q.currentDiskUsage = 0
	}
}

func (q *Quota) MemoryUsage() int64 {
	q.mu.RLock()
	defer q.mu.RUnlock()

	return q.currentMemoryUsage
}

func (q *Quota) DiskUsage() int64 {
	q.mu.RLock()
	defer q.mu.RUnlock()

	return q.currentDiskUsage
}

func (q *Quota) TryStartUpload() error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if q.activeUploads >= q.MaxUploads {
		log.Printf("WARN: Upload limit exceeded - current=%d, limit=%d",
			q.activeUploads, q.MaxUploads)
		return fmt.Errorf("%w: current=%d, limit=%d",
			ErrUploadLimitExceeded, q.activeUploads, q.MaxUploads)
	}

	q.activeUploads++
	return nil
}

func (q *Quota) FinishUpload() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.activeUploads--
	if q.activeUploads < 0 {
		q.activeUploads = 0
	}
}

func (q *Quota) ActiveUploads() int {
	q.mu.RLock()
	defer q.mu.RUnlock()

	return q.activeUploads
}
