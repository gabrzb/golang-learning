package main

import (
	"errors"
	"testing"
)

func TestFindUser(t *testing.T) {
	if name, err := findUser("1"); err != nil || name != "ana" {
		t.Errorf(`findUser("1") = %q, %v; want "ana", nil`, name, err)
	}
}

func TestFindUserNotFoundIsWrapped(t *testing.T) {
	_, err := findUser("9")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("error %v does not wrap ErrNotFound", err)
	}
	if err == ErrNotFound {
		t.Error("error has no added context")
	}
}

func TestFindUserInvalidID(t *testing.T) {
	_, err := findUser("abc")
	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error %v is not a *ValidationError", err)
	}
	if ve.Field != "id" {
		t.Errorf("Field = %q; want id", ve.Field)
	}
}

func TestCheckAge(t *testing.T) {
	if err := checkAge(30); err != nil {
		t.Errorf("checkAge(30) = %v; want nil", err)
	}
	if err := checkAge(-1); err == nil {
		t.Error("checkAge(-1) returned nil")
	}
}

// This test documents the bug instead of hiding it: the error is not nil
// even though the pointer inside it is.
func TestCheckAgeBuggyReturnsNonNilError(t *testing.T) {
	err := checkAgeBuggy(30)
	if err == nil {
		t.Fatal("expected the typed nil bug: err should not be nil")
	}
	var ve *ValidationError
	if !errors.As(err, &ve) || ve != nil {
		t.Errorf("want a nil *ValidationError inside the error, got %#v", err)
	}
}
