package main

import (
	"slices"
	"testing"
)

func TestPipeline(t *testing.T) {
	var got []int
	for v := range square(generate(1, 2, 3)) {
		got = append(got, v)
	}
	if want := []int{1, 4, 9}; !slices.Equal(got, want) {
		t.Errorf("pipeline = %v; want %v", got, want)
	}
}
