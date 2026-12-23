// Package structs has the exercises of stage 4.
package structs

type Point struct {
	X, Y float64
}

// Exercise 1: return the distance between two points. math.Hypot helps.
func (p Point) Distance(other Point) float64 {
	// TODO: write your solution.
	return 0
}

// Exercise 2: move the point. The receiver has to change for this to work.
func (p Point) Move(dx, dy float64) {
	// TODO: write your solution.
}

// Exercise 3: swap the values that a and b point to.
func Swap(a, b *int) {
	// TODO: write your solution.
}

// Exercise 4: return a pointer to the largest number, or nil when there are
// none. The caller uses it to change the slice, so a pointer to a copy fails.
func Largest(nums []int) *int {
	// TODO: write your solution.
	return nil
}
