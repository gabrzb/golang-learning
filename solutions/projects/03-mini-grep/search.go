package main

import (
	"iter"
	"strings"
)

// Match is a line that contains the pattern.
type Match struct {
	Number int // position in the text, starting from 1
	Line   string
}

// Search finds the lines of text that contain pattern, one at a time.
func Search(pattern, text string, ignoreCase bool) iter.Seq[Match] {
	if ignoreCase {
		pattern = strings.ToLower(pattern)
	}
	return func(yield func(Match) bool) {
		number := 0
		for line := range strings.Lines(text) {
			number++
			line = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
			candidate := line
			if ignoreCase {
				candidate = strings.ToLower(line)
			}
			if strings.Contains(candidate, pattern) && !yield(Match{number, line}) {
				return
			}
		}
	}
}
