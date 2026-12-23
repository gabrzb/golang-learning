package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	// A map literal. make(map[string]int) also creates an empty map.
	ages := map[string]int{
		"alice": 31,
		"bob":   25,
	}
	ages["carol"] = 40
	fmt.Println("ages:", ages, "len:", len(ages))

	// A missing key returns the zero value. Use the second result to tell them apart.
	fmt.Println("dave:", ages["dave"])
	if age, ok := ages["dave"]; !ok {
		fmt.Println("dave not found")
	} else {
		fmt.Println("dave is", age)
	}

	delete(ages, "bob")

	// Map iteration order is random. Sort the keys when order matters.
	for _, name := range slices.Sorted(maps.Keys(ages)) {
		fmt.Println(name, ages[name])
	}

	fmt.Println(wordCount("the cat and the hat"))

	// Writing to a nil map panics. Reading from one returns zero values.
	var m map[string]bool
	fmt.Println("read from nil map:", m["x"])
}

func wordCount(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(text) {
		counts[w]++
	}
	return counts
}
