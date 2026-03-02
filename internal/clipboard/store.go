package clipboard

import (
	"sync"
	"time"

	"github.com/airpaste/airpaste/internal/model"
)

type ClipboardStore interface {
	Add(item *model.ClipboardItem)
	Get(id string) (*model.ClipboardItem, bool)
	List() []*model.ClipboardItem
	Delete(id string) bool
	All() []*model.ClipboardItem
	Count() int
	UpdateAccessTime(id string) bool
}

type clipboardStore struct {
	items map[string]*model.ClipboardItem
	mu    sync.RWMutex
}

func NewClipboardStore() ClipboardStore {
	return &clipboardStore{
		items: make(map[string]*model.ClipboardItem),
	}
}

func (s *clipboardStore) Add(item *model.ClipboardItem) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.items[item.ID] = item
}

func (s *clipboardStore) Get(id string) (*model.ClipboardItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, exists := s.items[id]
	return item, exists
}

func (s *clipboardStore) List() []*model.ClipboardItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]*model.ClipboardItem, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}

	return items
}

func (s *clipboardStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[id]; exists {
		delete(s.items, id)
		return true
	}

	return false
}

func (s *clipboardStore) All() []*model.ClipboardItem {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]*model.ClipboardItem, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}

	return items
}

func (s *clipboardStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.items)
}

func (s *clipboardStore) UpdateAccessTime(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.items[id]
	if !exists {
		return false
	}

	item.LastAccessAt = time.Now()
	return true
}
