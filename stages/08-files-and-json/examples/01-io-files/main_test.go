package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountLines(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"one", 1},
		{"one\n", 1},
		{"one\ntwo\nthree", 3},
	}
	for _, tt := range tests {
		got, err := countLines(strings.NewReader(tt.in))
		if err != nil || got != tt.want {
			t.Errorf("countLines(%q) = %d, %v; want %d, nil", tt.in, got, err, tt.want)
		}
	}
}

func TestAppendLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt") // t.TempDir is removed after the test
	if err := os.WriteFile(path, []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := appendLines(path, "b", "c"); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "a\nb\nc\n" {
		t.Errorf("file = %q", got)
	}
}
