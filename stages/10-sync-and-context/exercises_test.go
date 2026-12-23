package syncing

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestEx1Visits(t *testing.T) {
	var visits Visits
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			visits.Add("/")
			visits.Add("/about")
			visits.Add("/")
		})
	}
	wg.Wait()
	for page, want := range map[string]int{"/": 200, "/about": 100, "/none": 0} {
		if got := visits.Count(page); got != want {
			t.Errorf("Count(%q) = %d; want %d", page, got, want)
		}
	}
}

func TestEx2Lazy(t *testing.T) {
	var calls atomic.Int32
	get := Lazy(func() string {
		calls.Add(1)
		return "config"
	})
	if get == nil {
		t.Fatal("Lazy = nil; want a function")
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("load ran %d times before the first call; want 0", n)
	}
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if got := get(); got != "config" {
				t.Errorf("get() = %q; want \"config\"", got)
			}
		})
	}
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Errorf("load ran %d times; want 1", n)
	}
}

func TestEx3WaitUntil(t *testing.T) {
	calls := 0
	err := WaitUntil(t.Context(), time.Millisecond, func() bool {
		calls++
		return calls == 3
	})
	if err != nil || calls != 3 {
		t.Errorf("err = %v after %d calls; want nil after 3", err, calls)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	err = WaitUntil(ctx, time.Millisecond, func() bool { return false })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v; want context.DeadlineExceeded", err)
	}
}
