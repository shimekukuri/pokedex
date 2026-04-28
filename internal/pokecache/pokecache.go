package pokecache

import (
	"sync"
	"time"
)

type CacheEntry struct {
	CreatedAt time.Time
	Value     []byte
}

type Cache struct {
	mutex *sync.RWMutex
	store map[string]CacheEntry
}

func NewCache(interval time.Duration) Cache {
	c := Cache{
		mutex: &sync.RWMutex{},
		store: make(map[string]CacheEntry, 50),
	}
	go c.ReapLoop(interval)
	return c
}

func (this *Cache) Add(key string, entry []byte) {
	this.mutex.Lock()
	this.store[key] = CacheEntry{
		Value:     entry,
		CreatedAt: time.Now(),
	}
	this.mutex.Unlock()
}

func (this *Cache) Get(key string) (CacheEntry, bool) {
	value, ok := this.store[key]
	return value, ok
}

func (this *Cache) Remove(key string) {
	delete(this.store, key)
}

func (this *Cache) ReapLoop(interval time.Duration) {
	t := time.NewTicker(time.Second * 5)

	for {
		<-t.C
		now := time.Now()
		for k, e := range this.store {
			exp := e.CreatedAt.Add(interval)
			if now.After(exp) {
				this.mutex.Lock()
				delete(this.store, k)
				this.mutex.Unlock()
			}
		}
	}
}
