package store

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// UserStore is a concurrent-safe in-memory store for User entities.
type UserStore struct {
	mu    sync.RWMutex
	items map[string]map[string]interface{}
	seq   atomic.Int64
}

// NewUserStore creates a new in-memory store.
func NewUserStore() *UserStore {
	return &UserStore{
		items: make(map[string]map[string]interface{}),
	}
}

// FindAll returns all items.
func (s *UserStore) FindAll() []map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]map[string]interface{}, 0, len(s.items))
	for _, v := range s.items {
		result = append(result, v)
	}
	return result
}

// FindByID returns a single item by ID.
func (s *UserStore) FindByID(id string) (map[string]interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

// Insert adds a new item and returns its generated ID.
func (s *UserStore) Insert(data map[string]interface{}) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := fmt.Sprintf("%%d", s.seq.Add(1))
	data["id"] = id
	s.items[id] = data
	return id
}

// Update modifies an existing item.
func (s *UserStore) Update(id string, data map[string]interface{}) bool {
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
func (s *UserStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}
