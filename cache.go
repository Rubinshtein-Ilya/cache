package cache

import (
	"errors"
	"sync"
	"time"
)

var ErrNotFound = errors.New("cache: key not found")

type item struct {
	value     any
	expiresAt time.Time
}

type Cache struct {
	mu   sync.RWMutex
	data map[string]item
	stop chan struct{}
}

func New() *Cache {
	c := &Cache{data: make(map[string]item), stop: make(chan struct{})}
	go c.cleanup(time.Second)
	return c
}

func (c *Cache) Set(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = item{value: value, expiresAt: time.Now().Add(ttl)}
}

func (c *Cache) Get(key string) (any, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	it, ok := c.data[key]
	if !ok || time.Now().After(it.expiresAt) {
		return nil, ErrNotFound
	}
	return it.value, nil
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

// Close останавливает фоновую очистку.
func (c *Cache) Close() { close(c.stop) }

func (c *Cache) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-c.stop:
			return
		case now := <-ticker.C:
			c.mu.Lock()
			for k, it := range c.data {
				if now.After(it.expiresAt) {
					delete(c.data, k)
				}
			}
			c.mu.Unlock()
		}
	}
}
