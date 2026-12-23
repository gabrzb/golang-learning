package collections

import (
	"maps"
	"slices"
	"testing"
)

func TestEx1Unique(t *testing.T) {
	got := Unique([]string{"b", "a", "b", "c", "a"})
	if want := []string{"b", "a", "c"}; !slices.Equal(got, want) {
		t.Errorf("Unique = %v; want %v", got, want)
	}
}

func TestEx2RemoveAt(t *testing.T) {
	items := []int{1, 2, 3, 4}
	for i, want := range [][]int{{2, 3, 4}, {1, 3, 4}, {1, 2, 4}, {1, 2, 3}} {
		if got := RemoveAt(items, i); !slices.Equal(got, want) {
			t.Errorf("RemoveAt(items, %d) = %v; want %v", i, got, want)
		}
	}
	if !slices.Equal(items, []int{1, 2, 3, 4}) {
		t.Errorf("the original slice changed to %v", items)
	}
}

func TestEx3GroupByLength(t *testing.T) {
	got := GroupByLength([]string{"go", "rust", "c", "is", "java"})
	want := map[int][]string{1: {"c"}, 2: {"go", "is"}, 4: {"rust", "java"}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("GroupByLength = %v; want %v", got, want)
	}
}

func TestEx4MostFrequent(t *testing.T) {
	tests := map[string]string{
		"the cat and the hat": "the",
		"b a b a c":           "a",
		"":                    "",
	}
	for text, want := range tests {
		if got := MostFrequent(text); got != want {
			t.Errorf("MostFrequent(%q) = %q; want %q", text, got, want)
		}
	}
}
