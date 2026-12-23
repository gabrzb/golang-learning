# Goroutines

A goroutine is a function running at the same time as the rest of your program. Go makes them cheap: each starts with a few kilobytes of stack, and the runtime spreads them over your CPU cores. Running thousands of goroutines is normal.

## Starting one

Put `go` in front of a function call:

```go
go say("from a goroutine")
say("from main")
```

The `go` statement returns at once, without waiting for the function to finish. In [`main.go`](examples/01-goroutines/main.go) both calls print their messages interleaved, because they run at the same time.

## Waiting for goroutines

When `main` returns, the program exits and every running goroutine dies with it. You need a way to wait. `sync.WaitGroup` is a counter for that:

```go
var wg sync.WaitGroup
for i := range 3 {
	wg.Add(1) // one more to wait for
	go func() {
		defer wg.Done() // this one is finished
		fmt.Println("worker", i, "done")
	}()
}
wg.Wait() // block until the counter reaches zero
```

Call `Add` before the `go` statement. If you call it inside the goroutine, `Wait` might run first and return too early.

Since Go 1.25, `wg.Go(f)` does the `Add`, the `go` and the `Done` in one call, which removes that mistake:

```go
wg.Go(func() { fmt.Println("fetched", url) })
```

Each loop iteration gets its own `i` and `url` (since Go 1.22), so every goroutine sees the value from its own iteration.

## Splitting work

`parallelSum` cuts a slice into chunks and sums each chunk in its own goroutine:

```
nums:    [1 2 3 4] [5 6 7 8] [9 10]
            │         │        │
         goroutine goroutine goroutine
            ▼         ▼        ▼
partial: [   10   ,   26   ,   19   ]  ──► total 55
```

Each goroutine writes only to its own slot in `partial`. No two goroutines touch the same variable, so the code needs no locking.

## Data races

If two goroutines write the same variable, or one writes while another reads, you have a data race. The result depends on timing and can differ on every run. Go has three ways to avoid it: give each goroutine its own data (as above), pass data through channels (the [Channels](02-channels.md) note), or guard shared data with a mutex (the [Sync](../10-sync-and-context/01-sync.md) note).

The race detector finds races while your code runs. Use it in tests:

```sh
go test -race ./...
```

It needs cgo, so on Windows you need a C compiler such as MinGW installed.

## Run it

```sh
go run ./stages/09-goroutines-and-channels/examples/01-goroutines
go test ./stages/09-goroutines-and-channels/examples/01-goroutines
```

Run the program several times and watch the order of the "worker" lines change.

Next: [Channels](02-channels.md)
