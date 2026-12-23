package main

import (
	"errors"
	"testing"
)

func TestScaleChangesOriginal(t *testing.T) {
	r := Rect{Width: 2, Height: 3}
	r.Scale(2)
	if r.Area() != 24 {
		t.Errorf("area after Scale(2) = %v; want 24", r.Area())
	}
}

func TestAccount(t *testing.T) {
	var acc Account
	acc.Deposit(100)

	if err := acc.Withdraw(150); !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("Withdraw(150) error = %v; want ErrInsufficientFunds", err)
	}
	if err := acc.Withdraw(40); err != nil {
		t.Fatalf("Withdraw(40) error = %v", err)
	}
	if got := acc.Balance(); got != 60 {
		t.Errorf("balance = %d; want 60", got)
	}
}
