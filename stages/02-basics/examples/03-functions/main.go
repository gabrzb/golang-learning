package main

import (
	"errors"
	"fmt"
	"strings"
)

func main() {
	// Functions can return several values. By convention the error comes last.
	q, err := divide(10, 3)
	fmt.Println("10/3 =", q, "err:", err)

	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}

	x, y := split(17)
	fmt.Println("split(17):", x, y)

	// Variadic: pass any number of ints, or spread a slice with ...
	fmt.Println("sum:", sum(1, 2, 3))
	nums := []int{4, 5, 6}
	fmt.Println("sum of slice:", sum(nums...))

	// Functions are values. You can pass them around.
	fmt.Println("doubled:", apply(nums, func(n int) int { return n * 2 }))
	fmt.Println("shout:", transform("go", strings.ToUpper))

	// A closure keeps access to the variables of the function that created it.
	next := counter()
	fmt.Println(next(), next(), next()) // 1 2 3

	other := counter()
	fmt.Println(other()) // 1: each closure has its own count
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Named results act as variables declared at the top of the function.
// A bare return sends them back. Keep this style for short functions.
func split(total int) (x, y int) {
	x = total * 4 / 9
	y = total - x
	return
}

func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

func apply(nums []int, f func(int) int) []int {
	out := make([]int, len(nums))
	for i, n := range nums {
		out[i] = f(n)
	}
	return out
}

func transform(s string, f func(string) string) string {
	return f(s)
}

func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
