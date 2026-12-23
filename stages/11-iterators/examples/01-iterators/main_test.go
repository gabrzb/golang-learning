package main

import (
	"slices"
	"testing"
)

func TestCountdown(t *testing.T) {
	if got, want := slices.Collect(Countdown(3)), []int{3, 2, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("Countdown(3) = %v; want %v", got, want)
	}
}

func TestTakeFilterOnInfiniteIterator(t *testing.T) {
	odd := func(n int) bool { return n%2 == 1 }
	tests := []struct {
		n    int
		want []int
	}{
		{0, nil},
		{1, []int{1}},
		{4, []int{1, 1, 3, 5}},
	}
	for _, tt := range tests {
		if got := slices.Collect(Take(Filter(Fibonacci(), odd), tt.n)); !slices.Equal(got, tt.want) {
			t.Errorf("Take(odd fibonacci, %d) = %v; want %v", tt.n, got, tt.want)
		}
	}
}

func TestBreakStopsIterator(t *testing.T) {
	// If an iterator ignored yield's false result, the runtime would panic here.
	var got []int
	for n := range Countdown(10) {
		if n == 8 {
			break
		}
		got = append(got, n)
	}
	if want := []int{10, 9}; !slices.Equal(got, want) {
		t.Errorf("got %v; want %v", got, want)
	}
}

func TestPlaylistAll(t *testing.T) {
	var p Playlist
	p.Add("a")
	p.Add("b")
	var positions []int
	for pos := range p.All() {
		positions = append(positions, pos)
	}
	if want := []int{1, 2}; !slices.Equal(positions, want) {
		t.Errorf("positions = %v; want %v", positions, want)
	}
}
