// Package syncing has the exercises of stage 10.
package syncing

import (
	"context"
	"time"
)

// Exercise 1: count visits per page. Several goroutines use it at the same
// time, and its zero value must be ready to use.
type Visits struct {
	// Choose the fields.
}

// Add counts one more visit to the page.
func (v *Visits) Add(page string) {
	// TODO: write your solution.
}

// Count returns how many visits the page had.
func (v *Visits) Count(page string) int {
	// TODO: write your solution.
	return 0
}

// Exercise 2: return a function that calls load only the first time and gives
// the same answer from then on, even when several goroutines call it.
func Lazy(load func() string) func() string {
	// TODO: write your solution.
	return nil
}

// Exercise 3: call ready every interval until it returns true. If the context
// ends first, stop and return its error.
func WaitUntil(ctx context.Context, interval time.Duration, ready func() bool) error {
	// TODO: write your solution.
	return nil
}
