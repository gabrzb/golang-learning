// Package interfaces has the exercises of stage 5.
package interfaces

import (
	"cmp"
	"fmt"
)

// Money is an amount in cents.
type Money int

// Exercise 1: implement fmt.Stringer, so that Money(1205) prints as $12.05.
// The amounts are never negative.
func (m Money) String() string {
	return fmt.Sprintf("$%d.%02d", int(m)/100, int(m)%100)
}

// Exercise 2: describe the value with a type switch: "nil", "int 3",
// "string of 4 bytes", the text of any fmt.Stringer, or "unknown".
func Describe(v any) string {
	switch v := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", v)
	case string:
		return fmt.Sprintf("string of %d bytes", len(v))
	case fmt.Stringer:
		return v.String()
	default:
		return "unknown"
	}
}

// Exercise 3: return the smallest item. With no items, return the zero value
// and false.
func Smallest[T cmp.Ordered](items []T) (T, bool) {
	var smallest T
	for i, item := range items {
		if i == 0 || item < smallest {
			smallest = item
		}
	}
	return smallest, len(items) > 0
}

// Exercise 4: a set of values without repetition. Its zero value must be ready
// to use, as in: var s Set[int].
type Set[T comparable] struct {
	items map[T]struct{}
}

// Add puts the value in the set.
func (s *Set[T]) Add(value T) {
	if s.items == nil {
		s.items = make(map[T]struct{})
	}
	s.items[value] = struct{}{}
}

// Has reports whether the value is in the set.
func (s *Set[T]) Has(value T) bool {
	_, ok := s.items[value]
	return ok
}

// Len returns how many values the set has.
func (s *Set[T]) Len() int {
	return len(s.items)
}
