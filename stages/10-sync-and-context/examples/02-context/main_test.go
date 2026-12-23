package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSlowOperationTimesOut(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err := slowOperation(ctx, time.Second)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v; want DeadlineExceeded", err)
	}
}

func TestSlowOperationCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := slowOperation(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v; want Canceled", err)
	}
}

func TestProduceStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	out := make(chan int)
	go produce(ctx, out)
	<-out
	cancel()

	// produce must close out after cancel. range would hang forever otherwise.
	for range out {
	}
}
