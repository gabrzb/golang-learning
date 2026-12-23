package main

import "fmt"

func main() {
	// An unbuffered channel blocks the sender until a receiver takes the value.
	done := make(chan string)
	go func() { done <- "work finished" }()
	fmt.Println(<-done)

	// A buffered channel accepts values until its buffer fills up.
	jobs := make(chan int, 2)
	jobs <- 1
	jobs <- 2
	fmt.Println("buffered:", len(jobs), "of", cap(jobs))

	// close tells receivers no more values will come. range stops after the last one.
	close(jobs)
	for j := range jobs {
		fmt.Println("job", j)
	}

	// Receiving from a closed channel returns the zero value and ok=false.
	v, ok := <-jobs
	fmt.Println("after close:", v, ok)

	// A pipeline: each stage is a goroutine connected by channels.
	for sq := range square(generate(1, 2, 3, 4)) {
		fmt.Println("square:", sq)
	}
}

// The result type <-chan int hands callers a receive-only channel.
// The goroutine owns sending, so it closes the channel when done.
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			out <- n
		}
	}()
	return out
}

// in is receive-only. The compiler rejects sends on it. out uses the same pattern as generate.
func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()
	return out
}
