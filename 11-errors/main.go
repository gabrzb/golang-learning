package main

import (
	"errors"
	"fmt"
	"strconv"
)

// A sentinel error is a package-level value that callers compare against.
var ErrNotFound = errors.New("not found")

// A custom error type carries extra data. Any type with Error() string is an error.
type ValidationError struct {
	Field string
	Value string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %q", e.Field, e.Value)
}

var users = map[int]string{1: "ana", 2: "bia"}

func findUser(rawID string) (string, error) {
	id, err := strconv.Atoi(rawID)
	if err != nil {
		return "", &ValidationError{Field: "id", Value: rawID}
	}
	name, ok := users[id]
	if !ok {
		// %w wraps the error: the message gains context and errors.Is still finds ErrNotFound.
		return "", fmt.Errorf("find user %d: %w", id, ErrNotFound)
	}
	return name, nil
}

func main() {
	for _, id := range []string{"1", "9", "abc"} {
		name, err := findUser(id)
		if err == nil {
			fmt.Println("found:", name)
			continue
		}
		fmt.Println("error:", err)

		// errors.Is walks the wrap chain looking for a specific value.
		if errors.Is(err, ErrNotFound) {
			fmt.Println("  -> show a 404")
		}

		// errors.As walks the chain looking for a type and fills the target.
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Println("  -> bad field:", ve.Field)
		}
	}

	// errors.Join combines several errors into one. Is and As check each of them.
	err := errors.Join(ErrNotFound, &ValidationError{Field: "email", Value: ""})
	fmt.Println("joined:", err)
	fmt.Println("joined contains ErrNotFound:", errors.Is(err, ErrNotFound))
}
