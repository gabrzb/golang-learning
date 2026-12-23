package interfaces

import (
	"fmt"
	"testing"
)

func TestEx1Money(t *testing.T) {
	for money, want := range map[Money]string{1205: "$12.05", 7: "$0.07", 300: "$3.00"} {
		if got := fmt.Sprint(money); got != want {
			t.Errorf("Sprint(Money(%d)) = %q; want %q", int(money), got, want)
		}
	}
}

// label keeps exercise 2 independent of exercise 1.
type label string

func (l label) String() string { return "label " + string(l) }

func TestEx2Describe(t *testing.T) {
	tests := []struct {
		value any
		want  string
	}{
		{nil, "nil"},
		{3, "int 3"},
		{"rust", "string of 4 bytes"},
		{label("a"), "label a"},
		{2.5, "unknown"},
	}
	for _, tt := range tests {
		if got := Describe(tt.value); got != tt.want {
			t.Errorf("Describe(%#v) = %q; want %q", tt.value, got, tt.want)
		}
	}
}

func TestEx3Smallest(t *testing.T) {
	if got, ok := Smallest([]int{3, 1, 2}); got != 1 || !ok {
		t.Errorf("Smallest of ints = %v, %v; want 1, true", got, ok)
	}
	if got, ok := Smallest([]string{"go", "c"}); got != "c" || !ok {
		t.Errorf("Smallest of strings = %q, %v; want \"c\", true", got, ok)
	}
	if got, ok := Smallest([]int{}); got != 0 || ok {
		t.Errorf("Smallest of nothing = %v, %v; want 0, false", got, ok)
	}
}

func TestEx4Set(t *testing.T) {
	var s Set[string]
	if s.Has("a") {
		t.Error("an empty set has \"a\"")
	}
	s.Add("a")
	s.Add("a")
	s.Add("b")
	if !s.Has("a") || !s.Has("b") || s.Has("c") {
		t.Error("Has is wrong after adding \"a\" and \"b\"")
	}
	if got := s.Len(); got != 2 {
		t.Errorf("Len = %d; want 2", got)
	}
}
