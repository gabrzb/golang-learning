// Package failures has the exercises of stage 6.
package failures

import "errors"

var ErrOutOfRange = errors.New("out of range")

// Exercise 1: turn the text into a port from 1 to 65535. Outside that range,
// return an error that wraps ErrOutOfRange. When the text isn't a number, wrap
// the error of strconv.Atoi.
func ParsePort(text string) (int, error) {
	// TODO: write your solution.
	return 0, nil
}

// LineError says on which line something failed.
type LineError struct {
	Line int
	Err  error
}

// Exercise 2: Error returns "line 3: " followed by the message of Err, and
// Unwrap lets errors.Is and errors.As see Err.
func (e *LineError) Error() string {
	// TODO: write your solution.
	return ""
}

func (e *LineError) Unwrap() error {
	// TODO: write your solution.
	return nil
}

// Exercise 3: add up the numbers, one per line. On a line that isn't a number,
// return 0 and a *LineError. Lines are counted from 1, and an empty text is 0.
func SumLines(text string) (int, error) {
	// TODO: write your solution.
	return 0, nil
}

// Exercise 4: run f. If it panics, return an error with the panic value in the
// message. Otherwise return nil.
func Safely(f func()) (err error) {
	// TODO: write your solution.
	return nil
}
