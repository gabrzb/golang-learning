// Package channels has the exercises of stage 9.
package channels

import (
	"errors"
	"sync"
	"time"
)

// Exercise 1: apply f to each number in its own goroutine. The results keep
// the order of nums.
func ParallelMap(nums []int, f func(int) int) []int {
	results := make([]int, len(nums))
	var wg sync.WaitGroup
	for i, n := range nums {
		wg.Go(func() { results[i] = f(n) })
	}
	wg.Wait()
	return results
}

// Exercise 2: return a channel with only the even numbers of in. Return right
// away, and close the channel when in is closed.
func Evens(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n%2 == 0 {
				out <- n
			}
		}
	}()
	return out
}

var ErrTimeout = errors.New("timeout")

// Exercise 3: return the first value to arrive from a or b. If none arrives
// before the timeout, return ErrTimeout.
func First(a, b <-chan string, timeout time.Duration) (string, error) {
	select {
	case value := <-a:
		return value, nil
	case value := <-b:
		return value, nil
	case <-time.After(timeout):
		return "", ErrTimeout
	}
}
