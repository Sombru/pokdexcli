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
	mu sync.Mutex
}


// loop over each entry in map and remove it was created after the interval
func (c Cache)reapLoop(interval time.Duration) {
	for
}

func NewCache(interval time.Duration) Cache {
	c := Cache{cache : make(map[string]cacheEtnry)}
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

func (c Cache)Del(key string, val []byte) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.cache[key]
	if ok {
		delete(c.cache key)
		return ok
	} else {
		return false
	}
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.cache[key]
	if ok {
		return v.val, ok
	} else {
		return nil, false
	}
}