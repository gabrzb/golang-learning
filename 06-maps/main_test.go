package main

import (
	"maps"
	"testing"
)

func TestWordCount(t *testing.T) {
	tests := []struct {
		text string
		want map[string]int
	}{
		{"", map[string]int{}},
		{"go", map[string]int{"go": 1}},
		{"the cat and the hat", map[string]int{"the": 2, "cat": 1, "and": 1, "hat": 1}},
		{"  spaced   out  ", map[string]int{"spaced": 1, "out": 1}},
	}
	for _, tt := range tests {
		if got := wordCount(tt.text); !maps.Equal(got, tt.want) {
			t.Errorf("wordCount(%q) = %v; want %v", tt.text, got, tt.want)
		}
	}
}
