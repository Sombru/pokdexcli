package pokecache

import (
	"sync"
	"time"
)

type cacheEtnry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
	cache map [string]cacheEtnry
	mu *sync.Mutex
}




// loop over each entry in map and remove it was created after the interval
func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now(), interval)
	}
}

func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.cache {
		if v.createdAt.Before(now.Add(-last)) {
			delete(c.cache, k)
		}
	}
}

func NewCache(interval time.Duration) Cache {
	c := Cache{cache : make(map[string]cacheEtnry), mu: &sync.Mutex{}}
	go c.reapLoop(interval)
	return c
}

func (c Cache)Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock() 
	c.cache[key] = cacheEtnry {
		createdAt: time.Now(),
		val: val,
	}
} 

func (c Cache)Del(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.cache[key]
	if ok {
		delete(c.cache, key)
		return ok
	} else {
		return false
	}
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.cache[key]
	return v.val, ok
}