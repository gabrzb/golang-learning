package structs

import (
	"slices"
	"testing"
)

func TestEx1Distance(t *testing.T) {
	if got := (Point{1, 1}).Distance(Point{4, 5}); got != 5 {
		t.Errorf("Distance = %v; want 5", got)
	}
}

func TestEx2Move(t *testing.T) {
	p := Point{1, 2}
	p.Move(3, -1)
	if want := (Point{4, 1}); p != want {
		t.Errorf("after Move, p = %v; want %v", p, want)
	}
}

func TestEx3Swap(t *testing.T) {
	a, b := 1, 2
	Swap(&a, &b)
	if a != 2 || b != 1 {
		t.Errorf("after Swap, a = %d and b = %d; want 2 and 1", a, b)
	}
}

func TestEx4Largest(t *testing.T) {
	if got := Largest(nil); got != nil {
		t.Errorf("Largest(nil) = %v; want nil", *got)
	}
	nums := []int{-5, -2, -9}
	largest := Largest(nums)
	if largest == nil {
		t.Fatal("Largest = nil; want a pointer to -2")
	}
	*largest = 0
	if !slices.Equal(nums, []int{-5, 0, -9}) {
		t.Errorf("changing through the pointer gave %v; want [-5 0 -9]", nums)
	}
}
