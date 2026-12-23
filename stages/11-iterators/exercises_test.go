package iterators

import (
	"slices"
	"testing"
)

func TestEx1Range(t *testing.T) {
	if got := slices.Collect(Range(2, 5)); !slices.Equal(got, []int{2, 3, 4}) {
		t.Errorf("Range(2, 5) = %v; want [2 3 4]", got)
	}
	if got := slices.Collect(Range(5, 2)); len(got) != 0 {
		t.Errorf("Range(5, 2) = %v; want nothing", got)
	}
	for range Range(0, 10) {
		break // panics if the iterator ignores the result of yield
	}
}

func TestEx2Map(t *testing.T) {
	calls := 0
	doubled := Map(slices.Values([]int{1, 2, 3}), func(n int) int {
		calls++
		return n * 2
	})
	if calls != 0 {
		t.Errorf("f ran %d times before the loop; want 0", calls)
	}
	for range doubled {
		break
	}
	if calls != 1 {
		t.Errorf("f ran %d times for one value; want 1", calls)
	}
	if got := slices.Collect(doubled); !slices.Equal(got, []int{2, 4, 6}) {
		t.Errorf("Map = %v; want [2 4 6]", got)
	}
}

func TestEx3Enumerate(t *testing.T) {
	letters := []string{"a", "b", "c"}
	count := 0
	for i, letter := range Enumerate(slices.Values(letters)) {
		if i != count || letter != letters[count] {
			t.Errorf("got %d, %q; want %d, %q", i, letter, count, letters[count])
		}
		count++
		if count == 2 {
			break
		}
	}
	if count != 2 {
		t.Errorf("the loop ran %d times; want 2", count)
	}
}

func TestEx4Sum(t *testing.T) {
	if got := Sum(slices.Values([]int{1, 2, 3})); got != 6 {
		t.Errorf("Sum = %d; want 6", got)
	}
}
