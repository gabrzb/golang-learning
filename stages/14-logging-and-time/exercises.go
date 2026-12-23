// Package observing has the exercises of stage 14.
package observing

import (
	"io"
	"log/slog"
	"time"
)

// Exercise 1: return a logger that writes JSON to w, from the Info level up.
// Any attribute with the key "password" shows "[hidden]" as its value: see
// ReplaceAttr in slog.HandlerOptions.
func NewLogger(w io.Writer) *slog.Logger {
	// TODO: write your solution.
	return slog.New(slog.DiscardHandler)
}

// Exercise 2: read a date such as "25/12/2026 18:30", in the time zone loc.
func ParseDate(text string, loc *time.Location) (time.Time, error) {
	// TODO: write your solution.
	return time.Time{}, nil
}

// Exercise 3: return how many days on the calendar separate the two dates, each
// read in its own time zone. From 23:00 to 01:00 of the next day is 1. Days
// with a clock change don't have 24 hours, so dividing b.Sub(a) isn't enough.
func DaysBetween(a, b time.Time) int {
	// TODO: write your solution.
	return 0
}
