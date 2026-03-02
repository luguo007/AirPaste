package clipboard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/airpaste/airpaste/internal/model"
)

var (
	ErrItemNotFound = errors.New("item not found")
	ErrInvalidTTL   = errors.New("invalid TTL duration")
)

type ClipboardManager interface {
	CreateText(content string, ttl time.Duration) (*model.ClipboardItem, error)
	CreateFromUpload(uploadID string, filename string, size int64, mime string, ttl time.Duration) (*model.ClipboardItem, error)

	List() ([]*model.ClipboardItem, error)
	Get(id string) (*model.ClipboardItem, error)
	Delete(id string) error

	UpdateAccessTime(id string) error

	DeleteFile(filePath string) error
	DeleteExpired(id string) error

	SetEventEmitter(emitter EventEmitter)
}

type clipboardManager struct {
	store        ClipboardStore
	cacheDir     string
	eventEmitter EventEmitter
}

func NewClipboardManager(store ClipboardStore, cacheDir string) ClipboardManager {
	return &clipboardManager{
		store:        store,
		cacheDir:     cacheDir,
		eventEmitter: &noopEmitter{},
	}
}

func (m *clipboardManager) SetEventEmitter(emitter EventEmitter) {
	m.eventEmitter = emitter
}

func (m *clipboardManager) CreateText(content string, ttl time.Duration) (*model.ClipboardItem, error) {
	if ttl <= 0 {
		return nil, ErrInvalidTTL
	}

	now := time.Now()
	item := &model.ClipboardItem{
		ID:           generateID(),
		Type:         model.TypeText,
		Title:        truncateString(content, 50),
		Content:      content,
		Size:         int64(len(content)),
		MIMEType:     "text/plain",
		Storage:      model.StorageMemory,
		CreatedAt:    now,
		LastAccessAt: now,
		ExpiresAt:    now.Add(ttl),
	}

	m.store.Add(item)

	m.eventEmitter.EmitItemCreated(item)

	return item, nil
}

func (m *clipboardManager) CreateFromUpload(uploadID string, filename string, size int64, mime string, ttl time.Duration) (*model.ClipboardItem, error) {
	if ttl <= 0 {
		return nil, ErrInvalidTTL
	}

	now := time.Now()
	item := &model.ClipboardItem{
		ID:           generateID(),
		Type:         model.TypeFile,
		Title:        filename,
		FilePath:     filepath.Join(m.cacheDir, "objects", uploadID),
		Size:         size,
		MIMEType:     mime,
		Storage:      model.StorageDisk,
		CreatedAt:    now,
		LastAccessAt: now,
		ExpiresAt:    now.Add(ttl),
	}

	m.store.Add(item)

	m.eventEmitter.EmitItemCreated(item)

	return item, nil
}

func (m *clipboardManager) List() ([]*model.ClipboardItem, error) {
	items := m.store.List()
	return items, nil
}

func (m *clipboardManager) Get(id string) (*model.ClipboardItem, error) {
	item, exists := m.store.Get(id)
	if !exists {
		return nil, ErrItemNotFound
	}

	return item, nil
}

func (m *clipboardManager) Delete(id string) error {
	if !m.store.Delete(id) {
		return ErrItemNotFound
	}

	m.eventEmitter.EmitItemDeleted(id)

	return nil
}

func (m *clipboardManager) UpdateAccessTime(id string) error {
	if !m.store.UpdateAccessTime(id) {
		return ErrItemNotFound
	}

	return nil
}

func generateID() string {
	return fmt.Sprintf("item_%d", time.Now().UnixNano())
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}

	return string(runes[:maxLen])
}

func (m *clipboardManager) DeleteFile(filePath string) error {
	if filePath == "" {
		return nil
	}

	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func (m *clipboardManager) DeleteExpired(id string) error {
	m.eventEmitter.EmitItemExpired(id)

	return nil
}
