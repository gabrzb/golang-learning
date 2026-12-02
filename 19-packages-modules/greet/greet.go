// Package greet builds greeting messages.
// The package name matches the folder name by convention.
package greet

import (
	"fmt"
	"strings"
)

// Names that start with an uppercase letter are exported.
var DefaultGreeting = "Hello"

func Hello(name string) string {
	return fmt.Sprintf("%s, %s!", DefaultGreeting, capitalize(name))
}

func Formal(first, last string) string {
	return fmt.Sprintf("Good day, %s %s.", capitalize(first), capitalize(last))
}

// capitalize is unexported: other packages cannot call it.
func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
