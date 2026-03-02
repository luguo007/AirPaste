package upload

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/airpaste/airpaste/internal/model"
)

type CleanupScheduler interface {
	Start(ctx context.Context) error
	Stop() error
	RunOnce() error
}

type uploadCleanupScheduler struct {
	manager  UploadManager
	interval time.Duration
	stopChan chan struct{}
	wg       sync.WaitGroup
}

func NewUploadCleanupScheduler(manager UploadManager, interval time.Duration) (CleanupScheduler, error) {
	if interval <= 0 {
		return nil, fmt.Errorf("cleanup interval must be positive")
	}

	return &uploadCleanupScheduler{
		manager:  manager,
		interval: interval,
		stopChan: make(chan struct{}),
	}, nil
}

func (s *uploadCleanupScheduler) Start(ctx context.Context) error {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()

		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Println("Upload cleanup scheduler stopped")
				return
			case <-s.stopChan:
				log.Println("Upload cleanup scheduler stopped")
				return
			case <-ticker.C:
				if err := s.RunOnce(); err != nil {
					log.Printf("Upload cleanup error: %v", err)
				}
			}
		}
	}()

	log.Printf("Upload cleanup scheduler started with interval: %v", s.interval)
	return nil
}

func (s *uploadCleanupScheduler) Stop() error {
	close(s.stopChan)
	s.wg.Wait()
	return nil
}

func (s *uploadCleanupScheduler) RunOnce() error {
	mgr, ok := s.manager.(*uploadManager)
	if !ok {
		return nil
	}

	mgr.mu.Lock()
	defer mgr.mu.Unlock()

	now := time.Now()
	var expiredSessions []*model.UploadSession

	for _, session := range mgr.sessions {
		if now.After(session.ExpiresAt) {
			expiredSessions = append(expiredSessions, session)
		}
	}

	for _, session := range expiredSessions {
		log.Printf("Cleaning up expired upload session: %s", session.UploadID)
		delete(mgr.sessions, session.UploadID)
		os.RemoveAll(session.TempDir)
		mgr.quota.FinishUpload()
		mgr.quota.ReleaseDisk(session.ReservedDiskSize)
	}

	if len(expiredSessions) > 0 {
		log.Printf("Cleaned up %d expired upload sessions", len(expiredSessions))
	}

	return nil
}
