package checks

import "testing"

func TestEx1Slug(t *testing.T) {
	tests := map[string]string{
		"Hello, Go World!": "hello-go-world",
		"  Go 1.27 -- out": "go-1-27-out",
		"Época":            "época",
		"!?":               "",
	}
	for title, want := range tests {
		t.Run(title, func(t *testing.T) {
			if got := Slug(title); got != want {
				t.Errorf("Slug(%q) = %q; want %q", title, got, want)
			}
		})
	}
}

func TestEx2Truncate(t *testing.T) {
	tests := []struct {
		text string
		n    int
		want string
	}{
		{"golang", 2, "go"},
		{"go", 5, "go"},
		{"ação", 3, "açã"},
		{"go", 0, ""},
	}
	for _, tt := range tests {
		if got := Truncate(tt.text, tt.n); got != tt.want {
			t.Errorf("Truncate(%q, %d) = %q; want %q", tt.text, tt.n, got, tt.want)
		}
	}
}

func TestEx3CheckMax(t *testing.T) {
	if err := CheckMax(func(a, b int) int { return max(a, b) }); err != nil {
		t.Errorf("a correct function was refused: %v", err)
	}
	bugs := map[string]func(a, b int) int{
		"always the first":  func(a, b int) int { return a },
		"always the second": func(a, b int) int { return b },
		"the smaller":       func(a, b int) int { return min(a, b) },
		"never negative":    func(a, b int) int { return max(a, b, 0) },
		"zero on a tie": func(a, b int) int {
			if a == b {
				return 0
			}
			return max(a, b)
		},
	}
	for name, bug := range bugs {
		if CheckMax(bug) == nil {
			t.Errorf("the bug %q was not found", name)
		}
	}
}
