package service

import (
	"container/list"
	"sync"
	"time"
)

type (
	LRUCache interface {
		Get(key string) (value any, ok bool)
		Put(key string, value any)
		Delete(key string) bool
	}

	lruCache struct {
		capcity      int
		store        map[string]entry
		m            sync.Mutex
		expiresAfter time.Duration
		list         *list.List
	}
)

func NewLruCache(size int, expiration time.Duration) LRUCache {
	return &lruCache{
		capcity:      size,
		store:        make(map[string]entry),
		expiresAfter: expiration,
		list:         list.New(),
	}
}

func (c *lruCache) Get(key string) (any, bool) {
	c.m.Lock()
	defer c.m.Unlock()

	if entry, exists := c.store[key]; exists {
		c.list.MoveToFront(entry.node)

		return entry.value, true
	}

	return nil, false
}

func (c *lruCache) Put(key string, value any) {
	c.m.Lock()
	defer c.m.Unlock()

	if entry, exists := c.store[key]; exists {
		c.list.MoveToFront(entry.node)
		return
	}

	if c.list.Len() >= c.capcity {
		lastNode := c.list.Back()
		if lastNode != nil {
			c.list.Remove(lastNode)
		}
		elem := lastNode.Value.(*list.Element)
		delete(c.store, elem.Value.(string))
	}

	n := &list.Element{Value: key}
	c.list.PushFront(n)

	c.store[key] = entry{
		value:     value,
		node:      n,
		expiresAt: time.Now().Add(c.expiresAfter),
	}
}

func (c *lruCache) Delete(key string) bool {
	if e, ok := c.store[key]; ok {
		delete(c.store, key)
		c.list.Remove(e.node)
		return true
	}

	return false
}
