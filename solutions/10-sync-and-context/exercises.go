// Package syncing has the exercises of stage 10.
package syncing

import (
	"context"
	"sync"
	"time"
)

// Exercise 1: count visits per page. Several goroutines use it at the same
// time, and its zero value must be ready to use.
type Visits struct {
	mu     sync.Mutex
	counts map[string]int
}

// Add counts one more visit to the page.
func (v *Visits) Add(page string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.counts == nil {
		v.counts = make(map[string]int)
	}
	v.counts[page]++
}

// Count returns how many visits the page had.
func (v *Visits) Count(page string) int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.counts[page]
}

// Exercise 2: return a function that calls load only the first time and gives
// the same answer from then on, even when several goroutines call it.
func Lazy(load func() string) func() string {
	var once sync.Once
	var value string
	return func() string {
		once.Do(func() { value = load() })
		return value
	}
}

// Exercise 3: call ready every interval until it returns true. If the context
// ends first, stop and return its error.
func WaitUntil(ctx context.Context, interval time.Duration, ready func() bool) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if ready() {
				return nil
			}
		}
	}
}
