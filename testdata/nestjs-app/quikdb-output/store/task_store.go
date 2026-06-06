package store

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// TaskStore is a concurrent-safe in-memory store for Task entities.
type TaskStore struct {
	mu    sync.RWMutex
	items map[string]map[string]interface{}
	seq   atomic.Int64
}

// NewTaskStore creates a new in-memory store.
func NewTaskStore() *TaskStore {
	return &TaskStore{
		items: make(map[string]map[string]interface{}),
	}
}

// FindAll returns all items.
func (s *TaskStore) FindAll() []map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]map[string]interface{}, 0, len(s.items))
	for _, v := range s.items {
		result = append(result, v)
	}
	return result
}

// FindByID returns a single item by ID.
func (s *TaskStore) FindByID(id string) (map[string]interface{}, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	return item, ok
}

// Insert adds a new item and returns its generated ID.
func (s *TaskStore) Insert(data map[string]interface{}) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := fmt.Sprintf("%%d", s.seq.Add(1))
	data["id"] = id
	s.items[id] = data
	return id
}

// Update modifies an existing item.
func (s *TaskStore) Update(id string, data map[string]interface{}) bool {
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
func (s *TaskStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	return true
}
