# 9. Goroutines and channels

A goroutine is cheap enough to start thousands of them. The hard part is knowing when they end and getting their results, and channels do both.

## Notes

1. [Goroutines](01-goroutines.md): running at the same time, and waiting
2. [Channels](02-channels.md): passing values and saying there are no more
3. [Select](03-select.md): waiting for several channels at once

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/09-goroutines-and-channels/README.md).

**A**

```go
ch := make(chan int)
ch <- 1
fmt.Println(<-ch)
```

**B**

```go
ch := make(chan int, 2)
ch <- 7
close(ch)
fmt.Println(<-ch, <-ch)
```

**C**

```go
ch := make(chan int)
select {
case v := <-ch:
	fmt.Println(v)
default:
	fmt.Println("nothing yet")
}
```

## Exercises

There are three exercises in [exercises.go](exercises.go). The tests give up after 5 seconds, so a goroutine that never ends shows up as a failure.

```bash
go test ./stages/09-goroutines-and-channels
go test ./stages/09-goroutines-and-channels -run Ex1   # only the first one
```

## Further reading

- [A Tour of Go: Goroutines](https://go.dev/tour/concurrency/1)
- [Go by Example: WaitGroups](https://gobyexample.com/waitgroups)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
- [A Tour of Go: Channels](https://go.dev/tour/concurrency/2)
- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [Effective Go: Share by communicating](https://go.dev/doc/effective_go#sharing)
- [A Tour of Go: Select](https://go.dev/tour/concurrency/5)
- [Go by Example: Timeouts](https://gobyexample.com/timeouts)
- [Go by Example: Non-Blocking Channel Operations](https://gobyexample.com/non-blocking-channel-operations)
