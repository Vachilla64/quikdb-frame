package store

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// PostStore is a concurrent-safe in-memory store for Post entities.
type PostStore struct {
	mu    sync.RWMutex
	items map[string]map[string]interface{}
	seq   atomic.Int64
}

// NewPostStore creates a new in-memory store.
func NewPostStore() *PostStore {
	return &PostStore{
		items: make(map[string]map[string]interface{}),
	}
}

// FindAll returns all items.
func (s *PostStore) FindAll() []map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]map[string]interface{}, 0, len(s.items))
	for _, v := range s.items {
		result = append(result, v)
	}
	return result
}

// FindByID returns a single item by ID.
func (s *PostStore) FindByID(id string) (map[string]interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

// Insert adds a new item and returns its generated ID.
func (s *PostStore) Insert(data map[string]interface{}) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := fmt.Sprintf("%%d", s.seq.Add(1))
	data["id"] = id
	s.items[id] = data
	return id
}

// Update modifies an existing item.
func (s *PostStore) Update(id string, data map[string]interface{}) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	data["id"] = id
	s.items[id] = data
	return true
}

// Delete removes an item by ID.
func (s *PostStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}
