// Package failures has the exercises of stage 6.
package failures

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrOutOfRange = errors.New("out of range")

// Exercise 1: turn the text into a port from 1 to 65535. Outside that range,
// return an error that wraps ErrOutOfRange. When the text isn't a number, wrap
// the error of strconv.Atoi.
func ParsePort(text string) (int, error) {
	port, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("parse port: %w", err)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port %d: %w", port, ErrOutOfRange)
	}
	return port, nil
}

// LineError says on which line something failed.
type LineError struct {
	Line int
	Err  error
}

// Exercise 2: Error returns "line 3: " followed by the message of Err, and
// Unwrap lets errors.Is and errors.As see Err.
func (e *LineError) Error() string {
	return fmt.Sprintf("line %d: %v", e.Line, e.Err)
}

func (e *LineError) Unwrap() error {
	return e.Err
}

// Exercise 3: add up the numbers, one per line. On a line that isn't a number,
// return 0 and a *LineError. Lines are counted from 1, and an empty text is 0.
func SumLines(text string) (int, error) {
	total, number := 0, 0
	for line := range strings.Lines(text) {
		number++
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return 0, &LineError{Line: number, Err: err}
		}
		total += n
	}
	return total, nil
}

// Exercise 4: run f. If it panics, return an error with the panic value in the
// message. Otherwise return nil.
func Safely(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	f()
	return nil
}
