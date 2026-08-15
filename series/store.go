package series

import (
	"sync"
	"example.com/go57/metric"
)

type Store struct {
	mu sync.RWMutex
	items map[string]metric.MetricPoint
}

func New() *Store { return &Store{items: make(map[string]metric.MetricPoint)} }

func (s *Store) Save(e metric.MetricPoint) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (metric.MetricPoint, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
