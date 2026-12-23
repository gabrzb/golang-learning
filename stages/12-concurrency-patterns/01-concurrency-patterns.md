# Concurrency Patterns

[Stages 9](../09-goroutines-and-channels/README.md) and [10](../10-sync-and-context/README.md) gave you the parts: goroutines, channels, `select`, mutexes and contexts. Real programs combine them in a few recurring shapes. This note builds four of them. Each one answers a question you will face: how many goroutines, who closes the channel, and what happens when one of them fails.

## Worker pool

Starting one goroutine per job works for ten jobs. For ten thousand jobs that each open a database connection, you want a fixed number of workers pulling from a shared queue:

```
             ┌─► worker ─┐
jobs ──► in ─┼─► worker ─┼─► out ──► results
             └─► worker ─┘
```

`workerPool` in [`main.go`](examples/01-concurrency-patterns/main.go) has three moving parts, and each one closes what it owns:

1. The workers range over `in` and send each result to `out`.
2. A feeder goroutine sends every job into `in`, then closes it. The close ends each worker's `range` loop.
3. A closer goroutine waits for all workers with `wg.Wait()`, then closes `out`. That close ends the `range` that collects results.

If you skip step 3, the collecting loop never ends: nobody closes `out`, so the program deadlocks. If you close `out` from a worker, the other workers panic when they send to it. The separate closer goroutine solves both.

Results arrive in the order jobs finish, not the order they went in. The output shows that, and the test sorts before comparing.

## Fan-in

Fan-in merges several channels into one. `merge` starts one goroutine per input that copies values to a shared `out`, and uses the same closer trick:

```go
go func() {
	wg.Wait()
	close(out)
}()
```

The consumer ranges over one channel and does not need to know how many producers exist.

## Semaphore

Sometimes one goroutine per task is fine, but only a few should run at once, for example to stay under an API's rate limit. A buffered channel works as a counter of free slots:

```go
sem := make(chan struct{}, limit)
for _, task := range tasks {
	sem <- struct{}{}        // take a slot, wait if none is free
	wg.Go(func() {
		defer func() { <-sem }() // give the slot back
		do(task)
	})
}
```

The channel's capacity is the limit. `struct{}` takes no memory; the values carry no data, only the count. `TestRunLimitedRespectsLimit` measures the peak number of running tasks and checks it never passes the limit.

## errgroup

The patterns above ignore errors. When you fetch ten URLs in parallel and one fails, you usually want the first error, and you want the other nine to stop. Writing that by hand takes a WaitGroup, a mutex for the error and a context. The `errgroup` package does it for you:

```go
g, ctx := errgroup.WithContext(ctx)
g.SetLimit(2)

for i, id := range ids {
	g.Go(func() error {
		item, err := fetch(ctx, id)
		if err != nil {
			return err
		}
		results[i] = item
		return nil
	})
}
err := g.Wait()
```

`g.Go` takes a function that returns an error. `g.Wait` waits for all of them and returns the first error. `WithContext` gives you a context that gets canceled as soon as any function fails, so `fetch` stops waiting. `SetLimit(2)` turns it into a semaphore as well.

Each goroutine writes only to its own index in `results`, so the results keep the order of `ids` without any locking.

`errgroup` lives in `golang.org/x/sync`, a module maintained by the Go team outside the standard library. This note adds it as the first dependency of the repository; see `go.mod`, and the [Packages and Modules](../07-packages-and-testing/01-packages-modules.md) note for how dependencies work.

## Picking a pattern

Use a worker pool when the number of jobs is large or unknown and each worker holds an expensive resource. Use a semaphore when a goroutine per task is fine and you only need a cap. Use `errgroup` when a failure in one task makes the others pointless. Use fan-in when several sources feed one consumer.

## Run it

```sh
go run ./stages/12-concurrency-patterns/examples/01-concurrency-patterns
go test ./stages/12-concurrency-patterns/examples/01-concurrency-patterns
```

Remove the closer goroutine from `workerPool` and run it to see the deadlock.
