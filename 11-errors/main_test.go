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
