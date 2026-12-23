package main

import (
	"sync/atomic"
	"testing"
	"time"
)

const limit = 5 * time.Second

// within fails the test if f takes too long, instead of waiting forever.
func within(t *testing.T, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatal("it took too long")
	}
}

func TestPoolCloseWaitsForAllTheJobs(t *testing.T) {
	var count atomic.Int32
	pool := NewPool(2)
	within(t, func() {
		for range 20 {
			pool.Execute(func() {
				time.Sleep(2 * time.Millisecond)
				count.Add(1)
			})
		}
		pool.Close()
	})
	if got := count.Load(); got != 20 {
		t.Errorf("%d jobs ran; want 20", got)
	}
}

// Each job waits for the others, so they only end if they run together.
func TestPoolRunsJobsAtTheSameTime(t *testing.T) {
	pool := NewPool(3)
	arrived, release := make(chan bool), make(chan bool)
	within(t, func() {
		for range 3 {
			pool.Execute(func() {
				arrived <- true
				<-release
			})
		}
		for range 3 {
			<-arrived
		}
		close(release)
		pool.Close()
	})
}

func TestPoolSurvivesAPanic(t *testing.T) {
	pool := NewPool(1)
	result := make(chan int, 1)
	within(t, func() {
		pool.Execute(func() { panic("this message is part of the test") })
		pool.Execute(func() { result <- 42 })
		<-result
		pool.Close()
	})
}

func TestPoolRefusesZeroGoroutines(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("NewPool(0) didn't panic")
		}
	}()
	NewPool(0)
}
