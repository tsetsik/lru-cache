package service

import (
	"container/list"
	"sync"
)

type (
	CacheStore interface {
		Get(key string) (any, bool)
		Put(key string, value any)
		List() []any
	}

	cacheStore struct {
		capacity int
		entries  map[string]*list.Element
		list     *list.List
		mu       sync.RWMutex
	}

	elementValue struct {
		key   string
		value any
	}
)

func NewCacheStore(capacity int) CacheStore {
	return &cacheStore{
		entries:  make(map[string]*list.Element),
		capacity: capacity,
		list:     list.New(),
	}
}

func (s *cacheStore) Get(key string) (any, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	e, exists := s.entries[key]
	if !exists {
		return nil, false
	}

	s.list.MoveToFront(e)
	if ev, ok := e.Value.(elementValue); ok {
		return ev.value, true
	}

	return nil, false
}

func (s *cacheStore) List() []any {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.list.Len() == 0 {
		return nil
	}

	element := s.list.Front()
	results := []any{}
	if headVal, exists := getElementValue(element); exists {
		results = append(results, headVal.value)
	}

	for e := element.Next(); e != nil; e = e.Next() {
		if eVal, exists := getElementValue(e); exists {
			results = append(results, eVal.value)
		}

		element = e
	}

	return results
}

func (s *cacheStore) Put(key string, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.entries) >= s.capacity {
		back := s.list.Back()
		if back != nil {
			s.list.Remove(back)
			if backVal, exists := getElementValue(back); exists {
				delete(s.entries, backVal.key)
			}
		}
	}

	if e, exists := s.entries[key]; exists {
		s.list.MoveToFront(e)
		e.Value = elementValue{key, value}
		return
	}

	element := s.list.PushFront(elementValue{key, value})
	s.entries[key] = element
}

func getElementValue(e *list.Element) (*elementValue, bool) {
	if ev, ok := e.Value.(elementValue); ok {
		return &ev, true
	}
	return nil, false
}
