package main

import (
	"fmt"
	"slices"
)

func main() {
	arrays()
	sliceBasics()
	sharing()
	slicesPackage()
}

func arrays() {
	// The length is part of an array's type. [3]int and [4]int are different types.
	var a [3]int
	a[0] = 10
	b := [...]string{"x", "y"} // ... lets the compiler count
	fmt.Println("arrays:", a, len(a), b)

	// Assigning an array copies every element.
	c := a
	c[0] = 99
	fmt.Println("original unchanged:", a[0])
}

func sliceBasics() {
	// A slice is a view over an array: pointer, length and capacity.
	s := []int{1, 2, 3}
	fmt.Println("slice:", s, "len", len(s), "cap", cap(s))

	// append returns a new slice header. Always assign the result.
	s = append(s, 4, 5)
	fmt.Println("appended:", s, "len", len(s), "cap", cap(s))

	// make preallocates when you know the size.
	squares := make([]int, 0, 5)
	for i := range 5 {
		squares = append(squares, i*i)
	}
	fmt.Println("squares:", squares)

	// A nil slice has len 0 and works with append and range.
	var empty []string
	fmt.Println("nil slice:", empty == nil, len(empty))

	// s[low:high] includes low and excludes high.
	fmt.Println("s[1:3] =", s[1:3], "s[:2] =", s[:2], "s[3:] =", s[3:])
}

func sharing() {
	// Sub-slices share the backing array. Writing to one shows in the other.
	base := []int{1, 2, 3, 4}
	part := base[:2]
	part[0] = 100
	fmt.Println("shared:", base)

	// copy makes an independent slice.
	clone := make([]int, len(base))
	copy(clone, base)
	clone[0] = 1
	fmt.Println("after copy:", base, clone)
}

func slicesPackage() {
	nums := []int{5, 2, 8, 1}
	slices.Sort(nums)
	fmt.Println("sorted:", nums)
	fmt.Println("contains 8:", slices.Contains(nums, 8))
	fmt.Println("index of 5:", slices.Index(nums, 5))
	fmt.Println("max:", slices.Max(nums))

	// A slice of slices builds a grid. Each row needs its own make.
	grid := make([][]string, 2)
	for i := range grid {
		grid[i] = make([]string, 3)
	}
	grid[1][2] = "X"
	fmt.Println("grid:", grid)
}
