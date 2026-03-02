package clipboard

import (
	"testing"
	"time"

	"github.com/airpaste/airpaste/internal/model"
)

func TestClipboardStore_Add(t *testing.T) {
	store := NewClipboardStore()

	item := &model.ClipboardItem{
		ID:        "test-id-1",
		Type:      model.TypeText,
		Title:     "Test Item",
		Content:   "Test content",
		Size:      12,
		CreatedAt: time.Now(),
	}

	store.Add(item)

	retrieved, exists := store.Get("test-id-1")
	if !exists {
		t.Fatal("Item should exist after Add")
	}

	if retrieved.ID != item.ID {
		t.Errorf("Expected ID %s, got %s", item.ID, retrieved.ID)
	}
}

func TestClipboardStore_Get(t *testing.T) {
	store := NewClipboardStore()

	_, exists := store.Get("non-existent")
	if exists {
		t.Error("Should not find non-existent item")
	}

	item := &model.ClipboardItem{
		ID:        "test-id-2",
		Type:      model.TypeText,
		Title:     "Test Item",
		Content:   "Test content",
		Size:      12,
		CreatedAt: time.Now(),
	}

	store.Add(item)

	retrieved, exists := store.Get("test-id-2")
	if !exists {
		t.Fatal("Item should exist")
	}

	if retrieved.Content != "Test content" {
		t.Errorf("Expected content 'Test content', got '%s'", retrieved.Content)
	}
}

func TestClipboardStore_List(t *testing.T) {
	store := NewClipboardStore()

	items := store.List()
	if len(items) != 0 {
		t.Errorf("Expected empty list, got %d items", len(items))
	}

	item1 := &model.ClipboardItem{
		ID:        "test-id-3",
		Type:      model.TypeText,
		Title:     "Test Item 1",
		Content:   "Content 1",
		Size:      9,
		CreatedAt: time.Now(),
	}

	item2 := &model.ClipboardItem{
		ID:        "test-id-4",
		Type:      model.TypeText,
		Title:     "Test Item 2",
		Content:   "Content 2",
		Size:      9,
		CreatedAt: time.Now(),
	}

	store.Add(item1)
	store.Add(item2)

	items = store.List()
	if len(items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items))
	}
}

func TestClipboardStore_Delete(t *testing.T) {
	store := NewClipboardStore()

	item := &model.ClipboardItem{
		ID:        "test-id-5",
		Type:      model.TypeText,
		Title:     "Test Item",
		Content:   "Test content",
		Size:      12,
		CreatedAt: time.Now(),
	}

	store.Add(item)

	deleted := store.Delete("test-id-5")
	if !deleted {
		t.Error("Delete should return true for existing item")
	}

	_, exists := store.Get("test-id-5")
	if exists {
		t.Error("Item should not exist after deletion")
	}

	deleted = store.Delete("test-id-5")
	if deleted {
		t.Error("Delete should return false for non-existent item")
	}
}

func TestClipboardStore_Count(t *testing.T) {
	store := NewClipboardStore()

	if count := store.Count(); count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}

	for i := 0; i < 5; i++ {
		item := &model.ClipboardItem{
			ID:        string(rune('a' + i)),
			Type:      model.TypeText,
			Title:     "Test Item",
			Content:   "Test content",
			Size:      12,
			CreatedAt: time.Now(),
		}
		store.Add(item)
	}

	if count := store.Count(); count != 5 {
		t.Errorf("Expected count 5, got %d", count)
	}
}

func TestClipboardManager_CreateText(t *testing.T) {
	store := NewClipboardStore()
	manager := NewClipboardManager(store, "/tmp/test-cache")

	item, err := manager.CreateText("Hello, World!", time.Hour)
	if err != nil {
		t.Fatalf("CreateText failed: %v", err)
	}

	if item.Type != model.TypeText {
		t.Errorf("Expected type %s, got %s", model.TypeText, item.Type)
	}

	if item.Content != "Hello, World!" {
		t.Errorf("Expected content 'Hello, World!', got '%s'", item.Content)
	}

	if item.Size != 13 {
		t.Errorf("Expected size 13, got %d", item.Size)
	}

	if item.Storage != model.StorageMemory {
		t.Errorf("Expected storage %s, got %s", model.StorageMemory, item.Storage)
	}

	if time.Since(item.CreatedAt) > time.Second {
		t.Error("CreatedAt should be recent")
	}

	if time.Until(item.ExpiresAt) > time.Hour || time.Until(item.ExpiresAt) < time.Hour-time.Second {
		t.Errorf("ExpiresAt should be approximately 1 hour from now")
	}
}

func TestClipboardManager_CreateText_InvalidTTL(t *testing.T) {
	store := NewClipboardStore()
	manager := NewClipboardManager(store, "/tmp/test-cache")

	_, err := manager.CreateText("Test", 0)
	if err != ErrInvalidTTL {
		t.Errorf("Expected ErrInvalidTTL, got %v", err)
	}

	_, err = manager.CreateText("Test", -1*time.Hour)
	if err != ErrInvalidTTL {
		t.Errorf("Expected ErrInvalidTTL, got %v", err)
	}
}

func TestClipboardManager_List(t *testing.T) {
	store := NewClipboardStore()
	manager := NewClipboardManager(store, "/tmp/test-cache")

	items, err := manager.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(items) != 0 {
		t.Errorf("Expected empty list, got %d items", len(items))
	}

	manager.CreateText("Item 1", time.Hour)
	manager.CreateText("Item 2", time.Hour)

	items, err = manager.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(items) != 2 {
		t.Errorf("Expected 2 items, got %d", len(items))
	}
}

func TestClipboardManager_Get(t *testing.T) {
	store := NewClipboardStore()
	manager := NewClipboardManager(store, "/tmp/test-cache")

	item, err := manager.CreateText("Test content", time.Hour)
	if err != nil {
		t.Fatalf("CreateText failed: %v", err)
	}

	retrieved, err := manager.Get(item.ID)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if retrieved.ID != item.ID {
		t.Errorf("Expected ID %s, got %s", item.ID, retrieved.ID)
	}

	if retrieved.Content != "Test content" {
		t.Errorf("Expected content 'Test content', got '%s'", retrieved.Content)
	}

	_, err = manager.Get("non-existent")
	if err != ErrItemNotFound {
		t.Errorf("Expected ErrItemNotFound, got %v", err)
	}
}

func TestClipboardManager_Delete(t *testing.T) {
	store := NewClipboardStore()
	manager := NewClipboardManager(store, "/tmp/test-cache")

	item, err := manager.CreateText("Test content", time.Hour)
	if err != nil {
		t.Fatalf("CreateText failed: %v", err)
	}

	err = manager.Delete(item.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	_, err = manager.Get(item.ID)
	if err != ErrItemNotFound {
		t.Errorf("Expected ErrItemNotFound after deletion, got %v", err)
	}

	err = manager.Delete("non-existent")
	if err != ErrItemNotFound {
		t.Errorf("Expected ErrItemNotFound, got %v", err)
	}
}

func TestClipboardManager_UpdateAccessTime(t *testing.T) {
	store := NewClipboardStore()
	manager := NewClipboardManager(store, "/tmp/test-cache")

	item, err := manager.CreateText("Test content", time.Hour)
	if err != nil {
		t.Fatalf("CreateText failed: %v", err)
	}

	originalAccessTime := item.LastAccessAt
	time.Sleep(10 * time.Millisecond)

	err = manager.UpdateAccessTime(item.ID)
	if err != nil {
		t.Fatalf("UpdateAccessTime failed: %v", err)
	}

	retrieved, _ := manager.Get(item.ID)
	if !retrieved.LastAccessAt.After(originalAccessTime) {
		t.Error("LastAccessAt should be updated")
	}

	err = manager.UpdateAccessTime("non-existent")
	if err != ErrItemNotFound {
		t.Errorf("Expected ErrItemNotFound, got %v", err)
	}
}

func TestTTLCleaner_RunOnce(t *testing.T) {
	store := NewClipboardStore()
	cleaner, err := NewTTLCleaner(store, time.Minute)
	if err != nil {
		t.Fatalf("Failed to create TTL cleaner: %v", err)
	}

	now := time.Now()

	expiredItem := &model.ClipboardItem{
		ID:        "expired-1",
		Type:      model.TypeText,
		Title:     "Expired Item",
		Content:   "Expired content",
		Size:      15,
		CreatedAt: now.Add(-2 * time.Hour),
		ExpiresAt: now.Add(-1 * time.Hour),
	}

	validItem := &model.ClipboardItem{
		ID:        "valid-1",
		Type:      model.TypeText,
		Title:     "Valid Item",
		Content:   "Valid content",
		Size:      13,
		CreatedAt: now,
		ExpiresAt: now.Add(1 * time.Hour),
	}

	store.Add(expiredItem)
	store.Add(validItem)

	deletedCount := cleaner.RunOnce()

	if deletedCount != 1 {
		t.Errorf("Expected 1 deleted item, got %d", deletedCount)
	}

	_, exists := store.Get("expired-1")
	if exists {
		t.Error("Expired item should be deleted")
	}

	_, exists = store.Get("valid-1")
	if !exists {
		t.Error("Valid item should still exist")
	}
}

func TestTTLCleaner_RunOnce_Empty(t *testing.T) {
	store := NewClipboardStore()
	cleaner, err := NewTTLCleaner(store, time.Minute)
	if err != nil {
		t.Fatalf("Failed to create TTL cleaner: %v", err)
	}

	deletedCount := cleaner.RunOnce()

	if deletedCount != 0 {
		t.Errorf("Expected 0 deleted items, got %d", deletedCount)
	}
}

func TestTTLCleaner_NewTTLCleaner_InvalidInterval(t *testing.T) {
	store := NewClipboardStore()

	_, err := NewTTLCleaner(store, 0)
	if err != ErrInvalidInterval {
		t.Errorf("Expected ErrInvalidInterval, got %v", err)
	}

	_, err = NewTTLCleaner(store, -1*time.Minute)
	if err != ErrInvalidInterval {
		t.Errorf("Expected ErrInvalidInterval, got %v", err)
	}
}

func TestTTLCleaner_Stop_MultipleCalls(t *testing.T) {
	store := NewClipboardStore()
	cleaner, err := NewTTLCleaner(store, time.Minute)
	if err != nil {
		t.Fatalf("Failed to create TTL cleaner: %v", err)
	}

	cleaner.Stop()
	cleaner.Stop()
	cleaner.Stop()
}
