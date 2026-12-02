package main

import "testing"

func TestSafeDivide(t *testing.T) {
	if got, err := safeDivide(10, 2); err != nil || got != 5 {
		t.Errorf("safeDivide(10, 2) = %d, %v; want 5, nil", got, err)
	}
	if _, err := safeDivide(1, 0); err == nil {
		t.Error("safeDivide(1, 0) returned no error")
	}
}

func TestDoubleOnReturn(t *testing.T) {
	if got := doubleOnReturn(); got != 42 {
		t.Errorf("doubleOnReturn() = %d; want 42", got)
	}
}
