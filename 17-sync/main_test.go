package main

import (
	"sync"
	"testing"
)

func TestCounterConcurrentInc(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for range 500 {
		wg.Go(c.Inc)
	}
	wg.Wait()
	if got := c.Value(); got != 500 {
		t.Errorf("Value() = %d; want 500", got)
	}
}

func TestCacheConcurrentAccess(t *testing.T) {
	var c Cache
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { c.Set("k", "v") })
		wg.Go(func() { c.Get("k") })
	}
	wg.Wait()
	if v, ok := c.Get("k"); !ok || v != "v" {
		t.Errorf(`Get("k") = %q, %v; want "v", true`, v, ok)
	}
}
