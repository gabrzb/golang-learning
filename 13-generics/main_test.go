package main

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	if got := Sum([]int{}); got != 0 {
		t.Errorf("Sum(empty) = %d; want 0", got)
	}
	if got := Sum([]Cents{100, 250}); got != 350 {
		t.Errorf("Sum(Cents) = %d; want 350", got)
	}
}

func TestMapFilter(t *testing.T) {
	got := Map(Filter([]int{1, 2, 3, 4}, func(n int) bool { return n > 2 }),
		func(n int) int { return n * 10 })
	if want := []int{30, 40}; !slices.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestStack(t *testing.T) {
	var s Stack[int]
	if _, ok := s.Pop(); ok {
		t.Fatal("Pop on empty stack returned ok")
	}
	s.Push(1)
	s.Push(2)
	for _, want := range []int{2, 1} {
		if got, ok := s.Pop(); !ok || got != want {
			t.Errorf("Pop() = %d, %v; want %d, true", got, ok, want)
		}
	}
}
