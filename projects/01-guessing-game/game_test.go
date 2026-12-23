package main

import "testing"

func TestHint(t *testing.T) {
	for guess, want := range map[int]string{10: "Too low!", 90: "Too high!", 50: ""} {
		if got := hint(guess, 50); got != want {
			t.Errorf("hint(%d, 50) = %q; want %q", guess, got, want)
		}
	}
}

func TestVictoryMessage(t *testing.T) {
	for tries, want := range map[int]string{1: "You got it in 1 try!", 3: "You got it in 3 tries!"} {
		if got := victoryMessage(tries); got != want {
			t.Errorf("victoryMessage(%d) = %q; want %q", tries, got, want)
		}
	}
}
