package cache

import (
	"sync"
	"time"

	"github.com/SSHorizon-ofc/HorizonChecker/internal/core/ports"
)

type item struct {
	value      interface{}
	expiration int64
}

type InMemoryCache struct {
	items sync.Map
}

func NewInMemoryCache(cleanupInterval time.Duration) ports.CacheManager {
	c := &InMemoryCache{}
	go c.startCleanup(cleanupInterval)
	return c
}

func (c *InMemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.items.Store(key, item{
		value:      value,
		expiration: time.Now().Add(ttl).UnixNano(),
	})
}

func (c *InMemoryCache) Get(key string) (interface{}, bool) {
	val, ok := c.items.Load(key)
	if !ok {
		return nil, false
	}

	it := val.(item)
	if time.Now().UnixNano() > it.expiration {
		c.items.Delete(key)
		return nil, false
	}

	return it.value, true
}

func (c *InMemoryCache) Delete(key string) {
	c.items.Delete(key)
}

func (c *InMemoryCache) startCleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		now := time.Now().UnixNano()
		c.items.Range(func(key, value interface{}) bool {
			it := value.(item)
			if now > it.expiration {
				c.items.Delete(key)
			}
			return true
		})
	}
}
