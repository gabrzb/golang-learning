// Package channels has the exercises of stage 9.
package channels

import (
	"errors"
	"time"
)

// Exercise 1: apply f to each number in its own goroutine. The results keep
// the order of nums.
func ParallelMap(nums []int, f func(int) int) []int {
	// TODO: write your solution.
	return nil
}

// Exercise 2: return a channel with only the even numbers of in. Return right
// away, and close the channel when in is closed.
func Evens(in <-chan int) <-chan int {
	// TODO: write your solution.
	return nil
}

var ErrTimeout = errors.New("timeout")

// Exercise 3: return the first value to arrive from a or b. If none arrives
// before the timeout, return ErrTimeout.
func First(a, b <-chan string, timeout time.Duration) (string, error) {
	// TODO: write your solution.
	return "", nil
}
