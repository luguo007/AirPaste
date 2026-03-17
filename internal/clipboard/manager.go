package clipboard

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/airpaste/airpaste/internal/model"
)

var (
	ErrItemNotFound = errors.New("item not found")
	ErrInvalidTTL   = errors.New("invalid TTL duration")
)

type ClipboardManager interface {
	CreateText(content string, ttl time.Duration) (*model.ClipboardItem, error)
	// CreateFromUpload creates a clipboard item from a completed upload session.
	// batchID, batchDisplayName, relativePath are optional (empty for normal uploads).
	CreateFromUpload(uploadID string, filename string, size int64, mime string, ttl time.Duration, batchID, batchDisplayName, relativePath string) (*model.ClipboardItem, error)

	List() ([]*model.ClipboardItem, error)
	Get(id string) (*model.ClipboardItem, error)
	Delete(id string) error

	UpdateAccessTime(id string) error

	DeleteFile(filePath string) error
	DeleteExpired(id string) error

	SetEventEmitter(emitter EventEmitter)

	// v1.2 mutations
	Pin(id string) (*model.ClipboardItem, error)
	Unpin(id string, defaultTTL time.Duration) (*model.ClipboardItem, error)
	UpdateTTL(id string, ttlHours float64, defaultTTL time.Duration) (*model.ClipboardItem, error)
	ListByBatchID(batchID string) ([]*model.ClipboardItem, error)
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

func (m *clipboardManager) CreateFromUpload(uploadID string, filename string, size int64, mime string, ttl time.Duration, batchID, batchDisplayName, relativePath string) (*model.ClipboardItem, error) {
	if ttl <= 0 {
		return nil, ErrInvalidTTL
	}

	ext := extractExtension(filename)
	now := time.Now()
	item := &model.ClipboardItem{
		ID:               generateID(),
		Type:             model.TypeFile,
		Title:            filename,
		FilePath:         filepath.Join(m.cacheDir, "objects", uploadID),
		Size:             size,
		MIMEType:         mime,
		Storage:          model.StorageDisk,
		CreatedAt:        now,
		LastAccessAt:     now,
		ExpiresAt:        now.Add(ttl),
		Extension:        ext,
		BatchID:          batchID,
		BatchDisplayName: batchDisplayName,
		RelativePath:     relativePath,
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

// extractExtension parses a file extension from filename (without the dot).
// Returns "" if no extension found.
func extractExtension(filename string) string {
	// Use path/filepath approach: find last dot after last slash
	base := filepath.Base(filename)
	idx := strings.LastIndex(base, ".")
	if idx < 0 || idx == len(base)-1 {
		return ""
	}
	return strings.ToLower(base[idx+1:])
}

// Pin sets is_pinned=true on the item, exempting it from TTL cleanup.
func (m *clipboardManager) Pin(id string) (*model.ClipboardItem, error) {
	item, exists := m.store.Get(id)
	if !exists {
		return nil, ErrItemNotFound
	}

	item.IsPinned = true
	return item, nil
}

// Unpin removes the pinned status.
// TTL recovery rule (§5.4.5 / §21.9):
//   - if original expires_at > now: keep original value
//   - if original expires_at <= now: set to now + defaultTTL
func (m *clipboardManager) Unpin(id string, defaultTTL time.Duration) (*model.ClipboardItem, error) {
	item, exists := m.store.Get(id)
	if !exists {
		return nil, ErrItemNotFound
	}

	item.IsPinned = false
	now := time.Now()
	if !item.ExpiresAt.After(now) {
		item.ExpiresAt = now.Add(defaultTTL)
	}
	return item, nil
}

// UpdateTTL updates expires_at to now + ttlHours.
// Constraint: ttlHours > 0
func (m *clipboardManager) UpdateTTL(id string, ttlHours float64, defaultTTL time.Duration) (*model.ClipboardItem, error) {
	if ttlHours <= 0 {
		return nil, ErrInvalidTTL
	}

	item, exists := m.store.Get(id)
	if !exists {
		return nil, ErrItemNotFound
	}

	ttl := time.Duration(ttlHours * float64(time.Hour))
	item.ExpiresAt = time.Now().Add(ttl)
	return item, nil
}

// ListByBatchID returns all items sharing the given batch_id, sorted by relative_path.
func (m *clipboardManager) ListByBatchID(batchID string) ([]*model.ClipboardItem, error) {
	if batchID == "" {
		return nil, fmt.Errorf("batch_id is required")
	}

	all := m.store.All()
	result := make([]*model.ClipboardItem, 0)
	for _, item := range all {
		if item.BatchID == batchID {
			result = append(result, item)
		}
	}

	// Stable sort by relative_path
	for i := 0; i < len(result)-1; i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].RelativePath < result[i].RelativePath {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	return result, nil
}
