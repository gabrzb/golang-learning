// Package collections has the exercises of stage 3.
package collections

import (
	"maps"
	"slices"
	"strings"
)

// Exercise 1: return the items without repetition, in the order they first
// appear.
func Unique(items []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// Exercise 2: return a slice without the item at index i. Don't change the
// slice you received: append(items[:i], items[i+1:]...) writes over it.
func RemoveAt(items []int, i int) []int {
	return slices.Concat(items[:i], items[i+1:])
}

// Exercise 3: group the words by their length in bytes, keeping their order.
func GroupByLength(words []string) map[int][]string {
	groups := make(map[int][]string)
	for _, word := range words {
		groups[len(word)] = append(groups[len(word)], word)
	}
	return groups
}

// Exercise 4: return the most frequent word of the text. On a tie, the first
// in alphabetical order wins. An empty text gives "".
func MostFrequent(text string) string {
	counts := make(map[string]int)
	for _, word := range strings.Fields(text) {
		counts[word]++
	}
	best := ""
	for _, word := range slices.Sorted(maps.Keys(counts)) {
		if counts[word] > counts[best] {
			best = word
		}
	}
	return best
}
