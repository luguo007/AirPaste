package clipboard

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/airpaste/airpaste/internal/model"
)

var (
	ErrInvalidInterval = errors.New("cleanup interval must be positive")
)

type TTLCleaner interface {
	Start(ctx context.Context)
	Stop()
	RunOnce() int
	RunOnceWithCallback(callback CleanupCallback) int
}

type ttlCleaner struct {
	store    ClipboardStore
	interval time.Duration
	stopChan chan struct{}
	stopOnce sync.Once
}

func NewTTLCleaner(store ClipboardStore, interval time.Duration) (TTLCleaner, error) {
	if interval <= 0 {
		return nil, ErrInvalidInterval
	}

	return &ttlCleaner{
		store:    store,
		interval: interval,
		stopChan: make(chan struct{}),
	}, nil
}

func (c *ttlCleaner) Start(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			deleted := c.RunOnce()
			if deleted > 0 {
				log.Printf("TTL cleanup: deleted %d expired items", deleted)
			}
		case <-c.stopChan:
			log.Println("TTL cleaner stopped")
			return
		case <-ctx.Done():
			log.Println("TTL cleaner stopped by context")
			return
		}
	}
}

func (c *ttlCleaner) Stop() {
	c.stopOnce.Do(func() {
		close(c.stopChan)
	})
}

func (c *ttlCleaner) RunOnce() int {
	now := time.Now()
	deletedCount := 0

	items := c.store.All()
	for _, item := range items {
		// v1.2: pinned items are exempt from TTL cleanup
		if !item.IsPinned && item.ExpiresAt.Before(now) {
			if c.store.Delete(item.ID) {
				deletedCount++
				log.Printf("Deleted expired item: %s (expired at %s)", item.ID, item.ExpiresAt.Format(time.RFC3339))
			}
		}
	}

	return deletedCount
}

type CleanupCallback func(item *model.ClipboardItem) error

func (c *ttlCleaner) RunOnceWithCallback(callback CleanupCallback) int {
	now := time.Now()
	deletedCount := 0

	items := c.store.All()
	for _, item := range items {
		// v1.2: pinned items are exempt from TTL cleanup
		if !item.IsPinned && item.ExpiresAt.Before(now) {
			var err error
			if callback != nil {
				err = callback(item)
			}
			if err == nil {
				if c.store.Delete(item.ID) {
					deletedCount++
				}
			}
		}
	}

	return deletedCount
}
