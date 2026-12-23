// Package patterns has the exercises of stage 12.
package patterns

import "context"

// Exercise 1: apply f to every item with at most workers calls at a time. The
// results keep the order of items.
func Process[T, U any](items []T, workers int, f func(T) U) []U {
	// TODO: write your solution.
	return nil
}

// Exercise 2: group the values of in into slices of size items. The last one
// may be smaller. Close the result when in is closed.
func Batch(in <-chan int, size int) <-chan []int {
	// TODO: write your solution.
	return nil
}

// Exercise 3: run the tasks at the same time. When one fails, cancel the
// context of the others. Wait for all of them and return the first error.
func RunAll(ctx context.Context, tasks ...func(context.Context) error) error {
	// TODO: write your solution.
	return nil
}
