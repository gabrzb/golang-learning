package main

import (
	"fmt"
	"strconv"
)

func main() {
	ifElse()
	switches()
	loops()
}

func ifElse() {
	n := 7
	if n%2 == 0 {
		fmt.Println(n, "is even")
	} else {
		fmt.Println(n, "is odd")
	}

	// if can run a short statement first. v and err exist only inside this if/else.
	if v, err := strconv.Atoi("42"); err != nil {
		fmt.Println("parse error:", err)
	} else {
		fmt.Println("parsed:", v)
	}
}

func switches() {
	// Each case breaks on its own. A case can list several values.
	day := "sat"
	switch day {
	case "sat", "sun":
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}

	// A switch with no value reads like an if/else chain.
	temp := 18
	switch {
	case temp < 10:
		fmt.Println("cold")
	case temp < 25:
		fmt.Println("mild")
	default:
		fmt.Println("hot")
	}
}

func loops() {
	// for is the only loop keyword. Classic form:
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// Condition only, like while in other languages.
	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println("first power of 2 >= 100:", n)

	// range over an integer counts from 0 to n-1.
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// range over a slice gives index and value.
	for i, fruit := range []string{"apple", "pear"} {
		fmt.Println(i, fruit)
	}

	// No condition means loop forever. Leave with break or return.
	tries := 0
	for {
		tries++
		if tries == 3 {
			break
		}
	}
	fmt.Println("tries:", tries)

	// A label lets break and continue target an outer loop.
outer:
	for i := range 3 {
		for j := range 3 {
			if j == 2 {
				continue outer
			}
			if i == 2 {
				break outer
			}
			fmt.Printf("(%d,%d) ", i, j)
		}
	}
	fmt.Println()
}
