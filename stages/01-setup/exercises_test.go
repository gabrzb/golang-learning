package setup

import "testing"

func TestEx1Add(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Errorf("Add(2, 3) = %d; want 5", got)
	}
}

func TestEx2Greet(t *testing.T) {
	if got := Greet("Ana"); got != "Hello, Ana!" {
		t.Errorf("Greet(%q) = %q; want %q", "Ana", got, "Hello, Ana!")
	}
}
