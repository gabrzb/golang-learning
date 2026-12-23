package main

import "iter"

// Match is a line that contains the pattern.
type Match struct {
	Number int // position in the text, starting from 1
	Line   string
}

// Search finds the lines of text that contain pattern, one at a time.
func Search(pattern, text string, ignoreCase bool) iter.Seq[Match] {
	// TODO: write your solution.
	return func(yield func(Match) bool) {}
}
