package misc

import (
	"maps"
	"sync"
)

type SyncMap[K comparable, V any] struct {
	mux   sync.RWMutex
	items map[K]V
}

func NewSyncMap[K comparable, V any](initial map[K]V) *SyncMap[K, V] {
	return &SyncMap[K, V]{items: initial}
}

func (s *SyncMap[K, V]) GetFunc(key K, forMissing func() V) V {
	defer s.mux.Unlock()
	s.mux.Lock()
	v, ok := s.items[key]
	if !ok {
		v = forMissing()
		s.items[key] = v
	}
	return v
}

func (s *SyncMap[K, V]) Get(key K) (V, bool) {
	defer s.mux.RUnlock()
	s.mux.RLock()
	v, ok := s.items[key]
	return v, ok
}
func (s *SyncMap[K, V]) Set(key K, value V) {
	defer s.mux.Unlock()
	s.mux.Lock()
	s.items[key] = value
}

func (s *SyncMap[K, V]) Del(key K) {
	defer s.mux.Unlock()
	s.mux.Lock()
	delete(s.items, key)
}
func (s *SyncMap[K, V]) Items() map[K]V {
	s.mux.RLock()
	defer s.mux.RUnlock()
	return maps.Clone(s.items)
}

func (s *SyncMap[K, V]) ReplaceAll(newItems map[K]V) {
	s.mux.Lock()
	defer s.mux.Unlock()
	s.items = newItems
}
