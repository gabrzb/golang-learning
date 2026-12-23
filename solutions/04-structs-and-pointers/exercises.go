// Package structs has the exercises of stage 4.
package structs

import "math"

type Point struct {
	X, Y float64
}

// Exercise 1: return the distance between two points. math.Hypot helps.
func (p Point) Distance(other Point) float64 {
	return math.Hypot(p.X-other.X, p.Y-other.Y)
}

// Exercise 2: move the point. The receiver has to change for this to work.
func (p *Point) Move(dx, dy float64) {
	p.X += dx
	p.Y += dy
}

// Exercise 3: swap the values that a and b point to.
func Swap(a, b *int) {
	*a, *b = *b, *a
}

// Exercise 4: return a pointer to the largest number, or nil when there are
// none. The caller uses it to change the slice, so a pointer to a copy fails.
func Largest(nums []int) *int {
	var largest *int
	for i := range nums {
		if largest == nil || nums[i] > *largest {
			largest = &nums[i]
		}
	}
	return largest
}
