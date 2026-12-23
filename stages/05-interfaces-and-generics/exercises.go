// Package interfaces has the exercises of stage 5.
package interfaces

import "cmp"

// Money is an amount in cents.
type Money int

// Exercise 1: implement fmt.Stringer, so that Money(1205) prints as $12.05.
// The amounts are never negative.
func (m Money) String() string {
	// TODO: write your solution.
	return ""
}

// Exercise 2: describe the value with a type switch: "nil", "int 3",
// "string of 4 bytes", the text of any fmt.Stringer, or "unknown".
func Describe(v any) string {
	// TODO: write your solution.
	return ""
}

// Exercise 3: return the smallest item. With no items, return the zero value
// and false.
func Smallest[T cmp.Ordered](items []T) (T, bool) {
	// TODO: write your solution.
	var zero T
	return zero, false
}

// Exercise 4: a set of values without repetition. Its zero value must be ready
// to use, as in: var s Set[int].
type Set[T comparable] struct {
	// Choose the fields.
}

// Add puts the value in the set.
func (s *Set[T]) Add(value T) {
	// TODO: write your solution.
}

// Has reports whether the value is in the set.
func (s *Set[T]) Has(value T) bool {
	// TODO: write your solution.
	return false
}

// Len returns how many values the set has.
func (s *Set[T]) Len() int {
	// TODO: write your solution.
	return 0
}
