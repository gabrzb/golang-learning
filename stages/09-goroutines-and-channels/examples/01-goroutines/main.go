package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// go starts a function in a new goroutine and moves on without waiting.
	go say("from a goroutine")
	say("from main")

	// When main returns, the program exits and kills running goroutines.
	// A WaitGroup lets main wait for them to finish.
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println("worker", i, "done") // each iteration has its own i
		}()
	}
	wg.Wait()

	// wg.Go does Add, go and Done in one call.
	var wg2 sync.WaitGroup
	for _, url := range []string{"a.com", "b.com"} {
		wg2.Go(func() { fmt.Println("fetched", url) })
	}
	wg2.Wait()

	fmt.Println("sum:", parallelSum([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 3))
}

func say(msg string) {
	for range 2 {
		fmt.Println(msg)
		time.Sleep(10 * time.Millisecond)
	}
}

// parallelSum splits nums into chunks and sums each one in its own goroutine.
// Every goroutine writes to its own slot in partial, so they never share a variable.
func parallelSum(nums []int, workers int) int {
	partial := make([]int, workers)
	size := (len(nums) + workers - 1) / workers

	var wg sync.WaitGroup
	for w := range workers {
		start := min(w*size, len(nums))
		end := min(start+size, len(nums))
		wg.Go(func() {
			for _, n := range nums[start:end] {
				partial[w] += n
			}
		})
	}
	wg.Wait()

	total := 0
	for _, p := range partial {
		total += p
	}
	return total
}
