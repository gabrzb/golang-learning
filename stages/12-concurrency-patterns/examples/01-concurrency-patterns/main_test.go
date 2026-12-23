package main

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerPoolProcessesEveryJob(t *testing.T) {
	got := workerPool([]int{1, 2, 3, 4, 5}, 2, func(n int) int { return n * 10 })
	slices.Sort(got) // completion order varies
	if want := []int{10, 20, 30, 40, 50}; !slices.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestMerge(t *testing.T) {
	var got []string
	for v := range merge(emit("a", 2), emit("b", 1)) {
		got = append(got, v)
	}
	slices.Sort(got)
	if want := []string{"a0", "a1", "b0"}; !slices.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestRunLimitedRespectsLimit(t *testing.T) {
	var running, peak atomic.Int32
	runLimited(make([]string, 10), 3, func(string) {
		n := running.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		running.Add(-1)
	})
	if p := peak.Load(); p > 3 {
		t.Errorf("peak concurrency = %d; want at most 3", p)
	}
}

func TestFetchAllKeepsOrder(t *testing.T) {
	got, err := fetchAll(context.Background(), []int{3, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"item-3", "item-1", "item-2"}; !slices.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestFetchAllReturnsFirstError(t *testing.T) {
	_, err := fetchAll(context.Background(), []int{50, -1, 50})
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v; want ErrNotFound", err)
	}
}
