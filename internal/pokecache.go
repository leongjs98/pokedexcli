package internal

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	data map[string]cacheEntry
	mu   sync.RWMutex
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		data: map[string]cacheEntry{},
		mu:   sync.RWMutex{},
	}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := c.data[key]
	entry.createdAt = time.Now()
	entry.val = val
	c.data[key] = entry
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if entry, ok := c.data[key]; ok {
		return entry.val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(1 * time.Second)
	for range ticker.C {
		c.mu.Lock()
		for key := range c.data {
			isOldEntry := time.Since(c.data[key].createdAt) > interval 
			if isOldEntry {
				delete(c.data, key)
			}
		}
		c.mu.Unlock()
	}
}
