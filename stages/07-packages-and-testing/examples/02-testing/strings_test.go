package main

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// A table-driven test: one slice of cases, one loop, one subtest per case.
func TestReverse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"one char", "a", "a"},
		{"ascii", "hello", "olleh"},
		{"multi-byte", "Hello, 世界", "界世 ,olleH"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Reverse(tt.in); got != tt.want {
				t.Errorf("Reverse(%q) = %q; want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"", true},
		{"racecar", true},
		{"Racecar", true},
		{"A man, a plan, a canal: Panama", true},
		{"golang", false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			if got := IsPalindrome(tt.in); got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v; want %v", tt.in, got, tt.want)
			}
		})
	}
}

// A benchmark. Run it with: go test -bench=. ./20-testing
func BenchmarkReverse(b *testing.B) {
	s := strings.Repeat("gopher", 100)
	for b.Loop() {
		Reverse(s)
	}
}

// An example is documentation that go test runs and checks against the Output comment.
func ExampleReverse() {
	fmt.Println(Reverse("stressed"))
	// Output: desserts
}

// A fuzz test. go test runs the seeds below. go test -fuzz=FuzzReverse ./20-testing
// generates random inputs and looks for a failing case.
func FuzzReverse(f *testing.F) {
	for _, seed := range []string{"", "a", "hello", "世界"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			t.Skip("Reverse works on valid UTF-8 only")
		}
		if got := Reverse(Reverse(s)); got != s {
			t.Errorf("Reverse(Reverse(%q)) = %q", s, got)
		}
	})
}
