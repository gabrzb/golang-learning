package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	// Worker pool: 3 workers share 6 jobs.
	squares := workerPool([]int{1, 2, 3, 4, 5, 6}, 3, func(n int) int {
		time.Sleep(10 * time.Millisecond) // pretend this is slow
		return n * n
	})
	fmt.Println("worker pool:", squares)

	// Fan-in: several producers, one consumer.
	for msg := range merge(emit("a", 2), emit("b", 2), emit("c", 2)) {
		fmt.Print(msg, " ")
	}
	fmt.Println()

	// Semaphore: start a goroutine per task, but run at most 2 at a time.
	runLimited([]string{"t1", "t2", "t3", "t4"}, 2, func(task string) {
		fmt.Println("running", task)
		time.Sleep(20 * time.Millisecond)
	})

	// errgroup: run in parallel, stop everything on the first error.
	items, err := fetchAll(context.Background(), []int{3, 1, 2})
	fmt.Println("fetchAll:", items, err)

	_, err = fetchAll(context.Background(), []int{5, -1, 4})
	fmt.Println("fetchAll with a bad id:", err)
}

// workerPool starts a fixed number of workers that pull jobs from one channel.
// Results arrive in completion order, not in job order.
func workerPool(jobs []int, workers int, work func(int) int) []int {
	in := make(chan int)
	out := make(chan int)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for job := range in {
				out <- work(job)
			}
		})
	}

	// Feed the jobs, then close in so the workers' range loops end.
	go func() {
		defer close(in)
		for _, job := range jobs {
			in <- job
		}
	}()

	// Close out after the last worker finishes, so the range below ends.
	go func() {
		wg.Wait()
		close(out)
	}()

	var results []int
	for r := range out {
		results = append(results, r)
	}
	return results
}

func emit(name string, n int) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for i := range n {
			out <- fmt.Sprintf("%s%d", name, i)
		}
	}()
	return out
}

// merge forwards values from every input channel to one output channel.
func merge[T any](inputs ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup
	for _, in := range inputs {
		wg.Go(func() {
			for v := range in {
				out <- v
			}
		})
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out
}

// runLimited uses a buffered channel as a semaphore: its capacity is the limit.
func runLimited(tasks []string, limit int, do func(string)) {
	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for _, task := range tasks {
		sem <- struct{}{} // blocks while limit tasks are running
		wg.Go(func() {
			defer func() { <-sem }()
			do(task)
		})
	}
	wg.Wait()
}

var ErrNotFound = errors.New("not found")

// fetchAll fetches every id in parallel, at most 2 at a time.
// The first error cancels ctx, so the other fetches stop early.
func fetchAll(ctx context.Context, ids []int) ([]string, error) {
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(2)

	results := make([]string, len(ids)) // each goroutine writes only its own index
	for i, id := range ids {
		g.Go(func() error {
			item, err := fetch(ctx, id)
			if err != nil {
				return fmt.Errorf("fetch %d: %w", id, err)
			}
			results[i] = item
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

func fetch(ctx context.Context, id int) (string, error) {
	if id < 0 {
		return "", ErrNotFound
	}
	select {
	case <-time.After(time.Duration(id) * 10 * time.Millisecond):
		return fmt.Sprintf("item-%d", id), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
