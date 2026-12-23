package main

import (
	"slices"
	"testing"
)

const text = "Rust is fast\nlearning rust\n\nÉpoque\n"

func TestSearch(t *testing.T) {
	tests := []struct {
		name, pattern string
		ignoreCase    bool
		want          []Match
	}{
		{"line and number", "rust", false, []Match{{2, "learning rust"}}},
		{"ignores case and keeps the original line", "RUST", true, []Match{{1, "Rust is fast"}, {2, "learning rust"}}},
		{"accented letters", "époque", true, []Match{{4, "Époque"}}},
		{"nothing found", "java", true, nil},
		{"empty pattern fits every line", "", false, []Match{{1, "Rust is fast"}, {2, "learning rust"}, {3, ""}, {4, "Époque"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Collect(Search(tt.pattern, text, tt.ignoreCase))
			if !slices.Equal(got, tt.want) {
				t.Errorf("Search(%q) = %v; want %v", tt.pattern, got, tt.want)
			}
		})
	}
}

func TestSearchCanStopEarly(t *testing.T) {
	count := 0
	for range Search("", text, false) {
		count++
		break // panics if the iterator ignores the result of yield
	}
	if count != 1 {
		t.Errorf("the loop ran %d times; want 1", count)
	}
}
