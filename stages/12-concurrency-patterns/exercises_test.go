package patterns

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

const limit = 5 * time.Second

func TestEx1Process(t *testing.T) {
	var running, peak atomic.Int32
	got := Process([]int{1, 2, 3, 4, 5, 6}, 2, func(n int) int {
		now := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		time.Sleep(20 * time.Millisecond)
		return n * 10
	})
	if want := []int{10, 20, 30, 40, 50, 60}; !slices.Equal(got, want) {
		t.Errorf("Process = %v; want %v", got, want)
	}
	if peak.Load() != 2 {
		t.Errorf("%d calls ran at the same time; want 2", peak.Load())
	}
}

func TestEx2Batch(t *testing.T) {
	in := make(chan int, 5)
	for n := range 5 {
		in <- n
	}
	close(in)
	out := Batch(in, 2)
	if out == nil {
		t.Fatal("Batch = nil; want a channel")
	}

	var got [][]int
	timeout := time.After(limit)
	for {
		select {
		case batch, ok := <-out:
			if ok {
				got = append(got, batch)
				continue
			}
			if want := [][]int{{0, 1}, {2, 3}, {4}}; !slices.EqualFunc(got, want, slices.Equal) {
				t.Errorf("Batch = %v; want %v", got, want)
			}
			return
		case <-timeout:
			t.Fatal("the channel was never closed")
		}
	}
}

func TestEx3RunAll(t *testing.T) {
	var count atomic.Int32
	ok := func(context.Context) error { count.Add(1); return nil }
	if err := RunAll(t.Context(), ok, ok, ok); err != nil || count.Load() != 3 {
		t.Errorf("err = %v after %d tasks; want nil after 3", err, count.Load())
	}

	errTask := errors.New("task failed")
	cancelled := false
	err := RunAll(t.Context(),
		func(ctx context.Context) error {
			select {
			case <-ctx.Done():
				cancelled = true
				return ctx.Err()
			case <-time.After(limit):
				return nil
			}
		},
		func(context.Context) error { return errTask },
	)
	if !errors.Is(err, errTask) {
		t.Errorf("err = %v; want %v", err, errTask)
	}
	if !cancelled {
		t.Error("the other task was not cancelled")
	}
}
