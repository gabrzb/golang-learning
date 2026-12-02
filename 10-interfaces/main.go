package main

import (
	"fmt"
	"math"
)

// An interface lists methods. Any type with those methods satisfies it.
// There is no "implements" keyword.
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

type Circle struct{ R float64 }

func (c Circle) Area() float64      { return math.Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.R }

// fmt calls String() on any value that satisfies fmt.Stringer.
func (c Circle) String() string { return fmt.Sprintf("Circle(r=%.1f)", c.R) }

// The compiler checks this line. It fails to build if Rect stops satisfying Shape.
var _ Shape = Rect{}

// Square has pointer receivers. The methods belong to *Square, so only a
// *Square satisfies Shape. A plain Square value does not.
type Square struct{ Side float64 }

func (s *Square) Area() float64      { return s.Side * s.Side }
func (s *Square) Perimeter() float64 { return 4 * s.Side }

var _ Shape = (*Square)(nil)

func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func main() {
	// Square{Side: 2} in this list would not compile: "Square does not implement Shape".
	shapes := []Shape{Rect{W: 2, H: 3}, Circle{R: 1}, &Square{Side: 2}}
	for _, s := range shapes {
		fmt.Printf("%v area=%.2f perimeter=%.2f\n", s, s.Area(), s.Perimeter())
	}
	fmt.Printf("total area: %.2f\n", TotalArea(shapes))

	// A type assertion pulls out the concrete type. The ok form avoids a panic.
	var s Shape = Circle{R: 2}
	if c, ok := s.(Circle); ok {
		fmt.Println("radius:", c.R)
	}

	// any (interface{}) accepts every type. A type switch branches on the concrete type.
	for _, v := range []any{42, "go", 3.5, Rect{}, nil} {
		describe(v)
	}
}

func describe(v any) {
	switch x := v.(type) {
	case int:
		fmt.Println("int, doubled:", x*2)
	case string:
		fmt.Println("string of length", len(x))
	case Shape:
		fmt.Println("a shape with area", x.Area())
	case nil:
		fmt.Println("nil")
	default:
		fmt.Printf("other type: %T\n", x)
	}
}
