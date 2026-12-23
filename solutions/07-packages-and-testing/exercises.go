// Package checks has the exercises of stage 7.
package checks

import (
	"fmt"
	"strings"
	"unicode"
)

// Exercise 1: turn a title into the end of a URL: lowercase letters and digits,
// with a single hyphen between words and none at the ends.
// "Hello, Go World!" becomes "hello-go-world".
func Slug(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "-")
}

// Exercise 2: keep at most n characters (runes, not bytes) of the text.
func Truncate(text string, n int) string {
	runes := []rune(text)
	if len(runes) <= n {
		return text
	}
	return string(runes[:n])
}

// Exercise 3: now you write the test. CheckMax receives a function that should
// return the larger of two numbers. Call it with a table of cases and return
// an error on the first wrong answer. The tests pass it functions with bugs.
func CheckMax(max func(a, b int) int) error {
	tests := []struct{ a, b, want int }{
		{1, 2, 2},
		{2, 1, 2},
		{3, 3, 3},
		{-1, -2, -1},
		{-2, -1, -1},
	}
	for _, tt := range tests {
		if got := max(tt.a, tt.b); got != tt.want {
			return fmt.Errorf("max(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
		}
	}
	return nil
}
