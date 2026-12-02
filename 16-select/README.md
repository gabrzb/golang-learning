# 16 Select

A receive like `<-ch` waits on one channel. Real programs often wait on several things at once: a result, a timeout, a stop signal. `select` handles that.

## Waiting on several channels

`select` looks like a `switch`, but each case is a channel operation. It blocks until one of them can proceed, then runs that case:

```go
select {
case msg := <-fast:
	fmt.Println("got", msg)
case msg := <-slow:
	fmt.Println("got", msg)
}
```

If several cases are ready at the same time, Go picks one at random, so no channel can starve the others.

## Timeouts

`time.After(d)` returns a channel that receives a value once, after `d`. Put it in a `select` and you have a timeout:

```go
select {
case r := <-result:
	fmt.Println(r)
case <-time.After(50 * time.Millisecond):
	fmt.Println("timed out")
}
```

Notice that `result` in `main.go` has a buffer of 1. When the timeout wins, nobody receives from `result`, and with an unbuffered channel the worker goroutine would block forever on its send. The buffer lets it finish and exit. This kind of goroutine leak is easy to miss.

## Non-blocking operations

A `default` case runs when no other case is ready, so the `select` never waits:

```go
select {
case queue <- i:
	fmt.Println("queued", i)
default:
	fmt.Println("queue full, dropped", i)
}
```

Use it to try a send or receive and move on, for example to drop work when a queue is full.

## Event loops

A `for` around a `select` gives you a loop that reacts to whatever happens next:

```go
for {
	select {
	case t := <-ticker.C:
		fmt.Println("tick", t)
	case <-stop:
		return
	}
}
```

This shape is everywhere in Go servers and workers. `time.NewTicker` sends on `ticker.C` at a fixed interval; call `ticker.Stop()` when you are done. In lesson 18 the `stop` channel becomes `ctx.Done()`.

## Run it

```sh
go run ./16-select
```

Change the timeout from 50 to 300 milliseconds and the result arrives in time.

## Further reading

- [A Tour of Go: Select](https://go.dev/tour/concurrency/5)
- [Go by Example: Timeouts](https://gobyexample.com/timeouts)
- [Go by Example: Non-Blocking Channel Operations](https://gobyexample.com/non-blocking-channel-operations)
