package main

import (
	"fmt"
	"unicode/utf8"
)

const Pi = 3.14159

type Weekday int

// iota starts at 0 and increases by one on each line of a const block.
const (
	Sunday Weekday = iota
	Monday
	Tuesday
)

func main() {
	// var declares a variable. Without a value it holds the zero value of its type.
	var age int
	var name string
	var ready bool
	fmt.Printf("zero values: %d %q %t\n", age, name, ready) // 0 "" false

	// := declares and infers the type. You can use it only inside functions.
	city := "Lisbon"
	count := 3
	ratio := 0.75
	fmt.Printf("types: %T %T %T\n", city, count, ratio) // string int float64

	// Go has no implicit conversions between numeric types.
	total := float64(count) * ratio
	fmt.Println("total:", total)

	// Sized integers exist for when you need them. They overflow by wrapping around.
	var small int8 = 127
	small++
	fmt.Println("int8 overflow:", small) // -128

	// A string holds bytes. len counts bytes; range walks runes (Unicode code points).
	word := "café"
	fmt.Println(len(word), "bytes,", utf8.RuneCountInString(word), "runes")
	for i, r := range word {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	// byte is an alias for uint8 and rune for int32.
	var b byte = 'A'
	var r rune = 'é'
	fmt.Println(b, r, string(r))

	// Assign several variables at once, which also gives you a swap.
	x, y := 1, 2
	x, y = y, x
	fmt.Println("swapped:", x, y)

	fmt.Println(Pi, Sunday, Monday, Tuesday)
}
