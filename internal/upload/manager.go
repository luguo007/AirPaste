package upload

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/airpaste/airpaste/internal/model"
	"github.com/airpaste/airpaste/internal/quota"
)

var (
	ErrSessionNotFound      = errors.New("upload session not found")
	ErrInvalidChunk         = errors.New("invalid chunk index")
	ErrChunkAlreadyUploaded = errors.New("chunk already uploaded")
	ErrUploadQuotaExceeded  = errors.New("upload quota exceeded")
)

type UploadManager interface {
	// InitUpload initializes an upload session. batchID, batchDisplayName, relativePath
	// are optional; pass empty strings for normal (non-batch) uploads.
	InitUpload(filename string, size int64, mime, batchID, batchDisplayName, relativePath string) (*model.UploadSession, error)

	UploadChunk(uploadID string, index int, r io.Reader) error

	CompleteUpload(uploadID string) error
	FinalizeUpload(uploadID string) error
	AbortUpload(uploadID string) error

	GetSession(uploadID string) (*model.UploadSession, error)
	CleanupSession(uploadID string) error
}

type uploadManager struct {
	sessions   map[string]*model.UploadSession
	cacheDir   string
	chunkSize  int64
	sessionTTL time.Duration
	quota      quota.QuotaManager
	mu         sync.RWMutex
}

func NewUploadManager(cacheDir string, chunkSize int64, sessionTTL time.Duration, quotaManager quota.QuotaManager) (UploadManager, error) {
	if chunkSize <= 0 {
		return nil, fmt.Errorf("chunkSize must be positive")
	}

	return &uploadManager{
		sessions:   make(map[string]*model.UploadSession),
		cacheDir:   cacheDir,
		chunkSize:  chunkSize,
		sessionTTL: sessionTTL,
		quota:      quotaManager,
	}, nil
}

func (m *uploadManager) InitUpload(filename string, size int64, mime, batchID, batchDisplayName, relativePath string) (*model.UploadSession, error) {
	if err := m.quota.TryStartUpload(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUploadQuotaExceeded, err)
	}

	if err := m.quota.ReserveDisk(size); err != nil {
		m.quota.FinishUpload()
		return nil, fmt.Errorf("failed to reserve disk quota: %w", err)
	}

	chunkCount := int(size / m.chunkSize)
	if size%m.chunkSize > 0 {
		chunkCount++
	}

	uploadID := fmt.Sprintf("upload_%d", time.Now().UnixNano())
	tempDir := filepath.Join(m.cacheDir, "uploads", uploadID)

	if err := os.MkdirAll(tempDir, 0755); err != nil {
		m.quota.FinishUpload()
		m.quota.ReleaseDisk(size)
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}

	now := time.Now()
	session := &model.UploadSession{
		UploadID:         uploadID,
		Filename:         filename,
		TotalSize:        size,
		ChunkSize:        m.chunkSize,
		ChunkCount:       chunkCount,
		Uploaded:         make([]bool, chunkCount),
		TempDir:          tempDir,
		MIMEType:         mime,
		CreatedAt:        now,
		ExpiresAt:        now.Add(m.sessionTTL),
		ReservedDiskSize: size,
		// v1.2 batch fields (empty for normal uploads)
		BatchID:          batchID,
		BatchDisplayName: batchDisplayName,
		RelativePath:     relativePath,
	}

	m.mu.Lock()
	m.sessions[uploadID] = session
	m.mu.Unlock()

	log.Printf("Upload initialized: id=%s, filename=%s, size=%d, chunks=%d",
		uploadID, filename, size, chunkCount)

	return session, nil
}

func (m *uploadManager) CleanupSession(uploadID string) error {
	m.mu.Lock()
	session, exists := m.sessions[uploadID]
	if !exists {
		m.mu.Unlock()
		return ErrSessionNotFound
	}
	delete(m.sessions, uploadID)
	m.mu.Unlock()

	os.RemoveAll(session.TempDir)
	m.quota.FinishUpload()
	m.quota.ReleaseDisk(session.ReservedDiskSize)

	return nil
}

func (m *uploadManager) UploadChunk(uploadID string, index int, r io.Reader) error {
	m.mu.RLock()
	session, exists := m.sessions[uploadID]
	m.mu.RUnlock()

	if !exists {
		return ErrSessionNotFound
	}

	if index < 0 || index >= session.ChunkCount {
		return ErrInvalidChunk
	}

	if session.Uploaded[index] {
		return ErrChunkAlreadyUploaded
	}

	chunkPath := filepath.Join(session.TempDir, fmt.Sprintf("chunk_%d", index))
	file, err := os.Create(chunkPath)
	if err != nil {
		return fmt.Errorf("failed to create chunk file: %w", err)
	}
	defer file.Close()

	limitedReader := io.LimitReader(r, session.ChunkSize+1)
	written, err := io.Copy(file, limitedReader)
	if err != nil {
		os.Remove(chunkPath)
		return fmt.Errorf("failed to write chunk: %w", err)
	}

	if written > session.ChunkSize {
		os.Remove(chunkPath)
		return fmt.Errorf("chunk size %d exceeds limit %d", written, session.ChunkSize)
	}

	if err := file.Close(); err != nil {
		os.Remove(chunkPath)
		return fmt.Errorf("failed to close chunk file: %w", err)
	}

	m.mu.Lock()
	session.Uploaded[index] = true
	m.mu.Unlock()

	return nil
}

func (m *uploadManager) CompleteUpload(uploadID string) error {
	m.mu.Lock()
	session, exists := m.sessions[uploadID]
	if !exists {
		m.mu.Unlock()
		return ErrSessionNotFound
	}

	for i, uploaded := range session.Uploaded {
		if !uploaded {
			m.mu.Unlock()
			return fmt.Errorf("%w: chunk %d not uploaded", ErrInvalidChunk, i)
		}
	}
	m.mu.Unlock()

	finalPath := filepath.Join(m.cacheDir, "objects", uploadID)
	if err := os.MkdirAll(filepath.Dir(finalPath), 0755); err != nil {
		return fmt.Errorf("failed to create objects directory: %w", err)
	}

	finalFile, err := os.Create(finalPath)
	if err != nil {
		return fmt.Errorf("failed to create final file: %w", err)
	}
	defer finalFile.Close()

	for i := 0; i < session.ChunkCount; i++ {
		chunkPath := filepath.Join(session.TempDir, fmt.Sprintf("chunk_%d", i))
		chunkFile, err := os.Open(chunkPath)
		if err != nil {
			return fmt.Errorf("failed to open chunk %d: %w", i, err)
		}

		if _, err := io.Copy(finalFile, chunkFile); err != nil {
			chunkFile.Close()
			return fmt.Errorf("failed to copy chunk %d: %w", i, err)
		}
		chunkFile.Close()

		if err := os.Remove(chunkPath); err != nil {
			return fmt.Errorf("failed to remove chunk %d: %w", i, err)
		}
	}

	if err := finalFile.Close(); err != nil {
		return fmt.Errorf("failed to close final file: %w", err)
	}

	log.Printf("Upload completed: id=%s, filename=%s, size=%d",
		uploadID, session.Filename, session.TotalSize)

	// 立即释放上传槽位：批次上传是顺序进行的，必须在 completeUpload 成功后
	// 立即归还 slot，否则下一个文件的 initUpload 会被 ErrUploadLimitExceeded 拒绝。
	// FinalizeUpload 仍会负责清理临时目录，但不再二次调用 FinishUpload。
	m.quota.FinishUpload()

	return nil
}

func (m *uploadManager) FinalizeUpload(uploadID string) error {
	m.mu.Lock()
	session, exists := m.sessions[uploadID]
	if !exists {
		m.mu.Unlock()
		return ErrSessionNotFound
	}
	delete(m.sessions, uploadID)
	m.mu.Unlock()

	// 只清理临时目录；slot 已在 CompleteUpload 中释放，不再重复调用 FinishUpload。
	os.RemoveAll(session.TempDir)

	return nil
}

func (m *uploadManager) AbortUpload(uploadID string) error {
	m.mu.Lock()
	session, exists := m.sessions[uploadID]
	if !exists {
		m.mu.Unlock()
		return ErrSessionNotFound
	}
	delete(m.sessions, uploadID)
	m.mu.Unlock()

	os.RemoveAll(session.TempDir)
	m.quota.FinishUpload()
	m.quota.ReleaseDisk(session.ReservedDiskSize)

	return nil
}

func (m *uploadManager) GetSession(uploadID string) (*model.UploadSession, error) {
	m.mu.RLock()
	session, exists := m.sessions[uploadID]
	m.mu.RUnlock()

	if !exists {
		return nil, ErrSessionNotFound
	}

	return session, nil
}
