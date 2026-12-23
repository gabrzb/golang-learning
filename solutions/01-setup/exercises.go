// Package setup has the exercises of stage 1.
package setup

import "fmt"

// Exercise 1: return the sum of a and b.
func Add(a, b int) int {
	return a + b
}

// Exercise 2: return a greeting such as "Hello, Ana!".
func Greet(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}
