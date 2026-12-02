package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Counter is safe to use from many goroutines. The zero value is ready to use.
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// Cache allows many readers at once, or one writer.
type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.data[key]
	return v, ok
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.data == nil {
		c.data = make(map[string]string)
	}
	c.data[key] = value
}

var loadConfig = sync.OnceValue(func() string {
	fmt.Println("loading config (runs once)")
	return "config-v1"
})

func main() {
	var wg sync.WaitGroup

	var c Counter
	for range 1000 {
		wg.Go(c.Inc)
	}
	wg.Wait()
	fmt.Println("mutex counter:", c.Value())

	// For a single number, an atomic type is simpler than a mutex.
	var hits atomic.Int64
	for range 1000 {
		wg.Go(func() { hits.Add(1) })
	}
	wg.Wait()
	fmt.Println("atomic counter:", hits.Load())

	var cache Cache
	cache.Set("lang", "go")
	v, _ := cache.Get("lang")
	fmt.Println("cache:", v)

	// sync.Once and OnceValue run their function a single time, even with many callers.
	for range 3 {
		wg.Go(func() { _ = loadConfig() })
	}
	wg.Wait()
	fmt.Println("config:", loadConfig())
}
