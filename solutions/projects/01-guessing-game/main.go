package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	secret := rand.IntN(100) + 1
	tries := 0
	input := bufio.NewScanner(os.Stdin)

	fmt.Println("I'm thinking of a number from 1 to 100.")
	for {
		fmt.Print("Your guess: ")
		if !input.Scan() {
			fmt.Println()
			return
		}
		guess, err := strconv.Atoi(strings.TrimSpace(input.Text()))
		if err != nil {
			fmt.Println("Please type a whole number.")
			continue
		}
		tries++
		message := hint(guess, secret)
		if message == "" {
			fmt.Println(victoryMessage(tries))
			return
		}
		fmt.Println(message)
	}
}
