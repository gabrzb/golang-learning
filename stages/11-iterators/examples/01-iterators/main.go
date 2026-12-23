package main

import (
	"fmt"
	"iter"
	"maps"
	"slices"
)

// Countdown returns an iterator. A for-range loop calls it with a yield
// function, and each yield(v) runs the loop body once with v.
func Countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i >= 0; i-- {
			if !yield(i) {
				return // the loop body used break or return
			}
		}
	}
}

// Fibonacci never ends on its own. The caller decides when to stop.
func Fibonacci() iter.Seq[int] {
	return func(yield func(int) bool) {
		a, b := 0, 1
		for {
			if !yield(a) {
				return
			}
			a, b = b, a+b
		}
	}
}

// Filter wraps another iterator. Nothing runs until someone ranges over the result.
func Filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// Take stops after n values, which makes infinite iterators safe to collect.
func Take[T any](seq iter.Seq[T], n int) iter.Seq[T] {
	return func(yield func(T) bool) {
		if n <= 0 {
			return
		}
		count := 0
		for v := range seq {
			if !yield(v) {
				return
			}
			count++
			if count == n {
				return
			}
		}
	}
}

// Playlist keeps its slice private and exposes an iterator instead.
type Playlist struct {
	songs []string
}

func (p *Playlist) Add(song string) {
	p.songs = append(p.songs, song)
}

// All yields two values per step, like ranging over a slice. That is iter.Seq2.
func (p *Playlist) All() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for i, song := range p.songs {
			if !yield(i+1, song) {
				return
			}
		}
	}
}

func main() {
	for n := range Countdown(3) {
		fmt.Print(n, " ")
	}
	fmt.Println()

	for n := range Fibonacci() {
		if n > 50 {
			break
		}
		fmt.Print(n, " ")
	}
	fmt.Println()

	// Iterators compose. slices.Collect gathers the values into a slice.
	isEven := func(n int) bool { return n%2 == 0 }
	evens := slices.Collect(Take(Filter(Fibonacci(), isEven), 5))
	fmt.Println("first 5 even fibonacci numbers:", evens)

	var p Playlist
	p.Add("Intro")
	p.Add("Outro")
	for pos, song := range p.All() {
		fmt.Println(pos, song)
	}

	// The standard library speaks iterators too.
	ages := map[string]int{"carol": 40, "ana": 31, "bia": 25}
	for _, name := range slices.Sorted(maps.Keys(ages)) {
		fmt.Println(name, ages[name])
	}
	for i, letter := range slices.Backward([]string{"a", "b", "c"}) {
		fmt.Print(i, letter, " ")
	}
	fmt.Println()
}
