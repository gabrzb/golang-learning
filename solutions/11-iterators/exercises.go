// Package iterators has the exercises of stage 11.
package iterators

import "iter"

// Exercise 1: deliver the numbers from start up to, but not including, end.
func Range(start, end int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for n := start; n < end; n++ {
			if !yield(n) {
				return
			}
		}
	}
}

// Exercise 2: deliver f applied to each value. Nothing runs before the loop
// starts, and nothing more runs after it stops.
func Map[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for value := range seq {
			if !yield(f(value)) {
				return
			}
		}
	}
}

// Exercise 3: deliver each value along with its position, starting from 0.
func Enumerate[T any](seq iter.Seq[T]) iter.Seq2[int, T] {
	return func(yield func(int, T) bool) {
		i := 0
		for value := range seq {
			if !yield(i, value) {
				return
			}
			i++
		}
	}
}

// Exercise 4: add up the values.
func Sum(seq iter.Seq[int]) int {
	total := 0
	for n := range seq {
		total += n
	}
	return total
}
