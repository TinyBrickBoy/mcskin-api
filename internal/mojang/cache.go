package mojang

import (
	"sync"
	"time"
)

type cacheEntry struct {
	skin    *Skin
	err     error
	expires time.Time
}

type cache struct {
	mu  sync.RWMutex
	ttl time.Duration
	m   map[string]cacheEntry
}

func newCache(ttl time.Duration) *cache {
	return &cache{ttl: ttl, m: make(map[string]cacheEntry)}
}

func (c *cache) get(key string) (*Skin, error, bool) {
	c.mu.RLock()
	e, ok := c.m[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		return nil, nil, false
	}
	return e.skin, e.err, true
}

func (c *cache) set(key string, skin *Skin, err error) {
	c.mu.Lock()
	c.m[key] = cacheEntry{skin: skin, err: err, expires: time.Now().Add(c.ttl)}
	c.mu.Unlock()
}

func (c *cache) evict() {
	c.mu.Lock()
	now := time.Now()
	for k, e := range c.m {
		if now.After(e.expires) {
			delete(c.m, k)
		}
	}
	c.mu.Unlock()
}
