package main

import (
	"math"
	"testing"
)

func TestTotalArea(t *testing.T) {
	tests := []struct {
		name   string
		shapes []Shape
		want   float64
	}{
		{"empty", nil, 0},
		{"one rect", []Shape{Rect{W: 2, H: 3}}, 6},
		{"rect and circle", []Shape{Rect{W: 1, H: 1}, Circle{R: 1}}, 1 + math.Pi},
		{"pointer to square", []Shape{&Square{Side: 3}}, 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := TotalArea(tt.shapes); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("TotalArea = %v; want %v", got, tt.want)
			}
		})
	}
}
