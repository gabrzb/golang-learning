package main

import (
	"slices"
	"testing"
)

func TestDivide(t *testing.T) {
	got, err := divide(10, 3)
	if err != nil || got != 3 {
		t.Errorf("divide(10, 3) = %d, %v; want 3, nil", got, err)
	}

	if _, err := divide(1, 0); err == nil {
		t.Error("divide(1, 0) returned no error")
	}
}

func TestSum(t *testing.T) {
	if got := sum(); got != 0 {
		t.Errorf("sum() = %d; want 0", got)
	}
	if got := sum(1, 2, 3); got != 6 {
		t.Errorf("sum(1, 2, 3) = %d; want 6", got)
	}
}

func TestApply(t *testing.T) {
	got := apply([]int{1, 2}, func(n int) int { return n + 1 })
	if want := []int{2, 3}; !slices.Equal(got, want) {
		t.Errorf("apply = %v; want %v", got, want)
	}
}

func TestCounterKeepsState(t *testing.T) {
	next := counter()
	next()
	next()
	if got := next(); got != 3 {
		t.Errorf("third call = %d; want 3", got)
	}
}
