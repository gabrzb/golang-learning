package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type ctxKey string

const requestIDKey ctxKey = "requestID"

func main() {
	// WithTimeout cancels the context after the duration. Always call cancel to free resources.
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := slowOperation(ctx, 200*time.Millisecond); errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("gave up:", err)
	}

	if err := slowOperation(context.Background(), 10*time.Millisecond); err == nil {
		fmt.Println("finished in time")
	}

	// WithCancel lets you stop work yourself, such as when the user quits.
	ctx, stop := context.WithCancel(context.Background())
	results := make(chan int)
	go produce(ctx, results)
	for n := range results {
		fmt.Println("got", n)
		if n == 3 {
			stop()
			break
		}
	}

	// WithValue carries request-scoped data, such as a request ID, across API boundaries.
	// Pass regular parameters through arguments, not through the context.
	ctx = context.WithValue(context.Background(), requestIDKey, "req-42")
	handle(ctx)
}

// Functions that may block take ctx as their first parameter.
func slowOperation(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func produce(ctx context.Context, out chan<- int) {
	defer close(out)
	for i := 1; ; i++ {
		select {
		case out <- i:
		case <-ctx.Done():
			return
		}
	}
}

func handle(ctx context.Context) {
	id, _ := ctx.Value(requestIDKey).(string)
	fmt.Println("handling", id)
}
