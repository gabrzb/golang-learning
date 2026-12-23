// Package patterns has the exercises of stage 12.
package patterns

import (
	"context"
	"sync"

	"golang.org/x/sync/errgroup"
)

// Exercise 1: apply f to every item with at most workers calls at a time. The
// results keep the order of items.
func Process[T, U any](items []T, workers int, f func(T) U) []U {
	results := make([]U, len(items))
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for i, item := range items {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			results[i] = f(item)
		})
	}
	wg.Wait()
	return results
}

// Exercise 2: group the values of in into slices of size items. The last one
// may be smaller. Close the result when in is closed.
func Batch(in <-chan int, size int) <-chan []int {
	out := make(chan []int)
	go func() {
		defer close(out)
		var batch []int
		for n := range in {
			batch = append(batch, n)
			if len(batch) == size {
				out <- batch
				batch = nil // a new slice: the receiver owns the old one
			}
		}
		if len(batch) > 0 {
			out <- batch
		}
	}()
	return out
}

// Exercise 3: run the tasks at the same time. When one fails, cancel the
// context of the others. Wait for all of them and return the first error.
func RunAll(ctx context.Context, tasks ...func(context.Context) error) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, task := range tasks {
		group.Go(func() error { return task(ctx) })
	}
	return group.Wait()
}
