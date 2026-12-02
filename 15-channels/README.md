# 15 Channels

Goroutines need a way to talk to each other. A channel is a typed pipe: one goroutine sends a value in, another receives it. The Go proverb sums up the idea: "Do not communicate by sharing memory; share memory by communicating."

## Sending and receiving

```go
done := make(chan string)
go func() { done <- "work finished" }() // send
fmt.Println(<-done)                      // receive
```

The arrow shows the direction the data moves. `ch <- v` sends `v` into the channel. `<-ch` takes a value out.

## Unbuffered and buffered

A channel made with `make(chan T)` has no buffer. A send waits until another goroutine receives, and a receive waits until another goroutine sends. The two goroutines meet at that point, which makes an unbuffered channel a synchronization tool as well as a pipe.

`make(chan T, n)` creates a buffer for `n` values. Sends succeed without a receiver until the buffer is full; receives succeed while it has values.

```go
jobs := make(chan int, 2)
jobs <- 1
jobs <- 2 // still fine, buffer holds 2
// jobs <- 3 would block here
```

Start with unbuffered channels. Add a buffer when you have a measured reason, such as smoothing out bursts.

## Closing

The sender closes a channel to say "no more values". Receivers can then use `range`, which stops after the last value:

```go
close(jobs)
for j := range jobs {
	fmt.Println("job", j)
}
```

Receiving from a closed channel returns the zero value at once. The comma-ok form tells you whether the value is real: `v, ok := <-jobs` gives `ok == false` once the channel is closed and empty.

Only the sender closes, and only once. Sending on a closed channel panics.

## Pipelines

Channels let you chain stages, each running in its own goroutine:

```
generate(1,2,3,4) ──chan──► square ──chan──► main (range)
     1,2,3,4                1,4,9,16
```

Each stage owns its output channel: it creates it, sends to it and closes it with `defer close(out)` when its input runs out. The close travels down the pipeline, and the `range` in `main` ends.

The function signatures use directional channel types. `<-chan int` is receive-only; `chan<- int` is send-only. The compiler then rejects a stage that tries to send on its input.

## Deadlocks

If every goroutine is blocked waiting on a channel, nothing can ever move again. The runtime detects this and stops with `fatal error: all goroutines are asleep - deadlock!`. The most common cause is sending on an unbuffered channel with nobody receiving, or ranging over a channel nobody closes.

## Run it

```sh
go run ./15-channels
go test ./15-channels
```

Delete the `close(jobs)` line and run it to see the deadlock error.

## Further reading

- [A Tour of Go: Channels](https://go.dev/tour/concurrency/2)
- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [Effective Go: Share by communicating](https://go.dev/doc/effective_go#sharing)
