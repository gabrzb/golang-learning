package main

import "fmt"

// hint compares the guess with the secret number. It returns "Too low!",
// "Too high!" or an empty text when the guess is correct.
func hint(guess, secret int) string {
	switch {
	case guess < secret:
		return "Too low!"
	case guess > secret:
		return "Too high!"
	default:
		return ""
	}
}

// victoryMessage returns the final message: "You got it in 3 tries!", or
// "1 try" when it was the first guess.
func victoryMessage(tries int) string {
	if tries == 1 {
		return "You got it in 1 try!"
	}
	return fmt.Sprintf("You got it in %d tries!", tries)
}
