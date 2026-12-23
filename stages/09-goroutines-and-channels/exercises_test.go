package channels

import (
	"errors"
	"slices"
	"testing"
	"time"
)

const limit = 5 * time.Second

func TestEx1ParallelMap(t *testing.T) {
	// Each call waits for the others, so they only end if they run together.
	arrived, release := make(chan bool), make(chan bool)
	go func() {
		for range 3 {
			<-arrived
		}
		close(release)
	}()

	done := make(chan []int, 1)
	go func() {
		done <- ParallelMap([]int{1, 2, 3}, func(n int) int {
			arrived <- true
			<-release
			return n * n
		})
	}()
	select {
	case got := <-done:
		if want := []int{1, 4, 9}; !slices.Equal(got, want) {
			t.Errorf("ParallelMap = %v; want %v", got, want)
		}
	case <-time.After(limit):
		t.Fatal("the calls are running one at a time")
	}
}

func TestEx2Evens(t *testing.T) {
	in := make(chan int)
	out := Evens(in)
	if out == nil {
		t.Fatal("Evens = nil; want a channel")
	}
	go func() {
		defer close(in)
		for n := range 7 {
			in <- n
		}
	}()

	var got []int
	timeout := time.After(limit)
	for {
		select {
		case n, ok := <-out:
			if ok {
				got = append(got, n)
				continue
			}
			if want := []int{0, 2, 4, 6}; !slices.Equal(got, want) {
				t.Errorf("Evens = %v; want %v", got, want)
			}
			return
		case <-timeout:
			t.Fatal("the channel was never closed")
		}
	}
}

func TestEx3First(t *testing.T) {
	silent := make(chan string)
	ready := func(value string) <-chan string {
		ch := make(chan string, 1)
		ch <- value
		return ch
	}

	if got, err := First(ready("a"), silent, limit); got != "a" || err != nil {
		t.Errorf("First = %q, %v; want \"a\", nil", got, err)
	}
	if got, err := First(silent, ready("b"), limit); got != "b" || err != nil {
		t.Errorf("First = %q, %v; want \"b\", nil", got, err)
	}
	if _, err := First(silent, silent, time.Millisecond); !errors.Is(err, ErrTimeout) {
		t.Errorf("error = %v; want ErrTimeout", err)
	}
}
