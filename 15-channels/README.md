# 15 Channels

```sh
go run ./15-channels
go test ./15-channels
```

- A channel passes values between goroutines: `ch <- v` sends, `v := <-ch` receives.
- Unbuffered (`make(chan T)`): send and receive wait for each other.
- Buffered (`make(chan T, n)`): sends block only when the buffer is full.
- The sender closes the channel. `for v := range ch` reads until it is closed.
- `chan<- T` is send-only and `<-chan T` is receive-only. Use them in signatures to state intent.
- If every goroutine is blocked on a channel, the runtime stops with `all goroutines are asleep - deadlock!`.

## Links

- [A Tour of Go: Channels](https://go.dev/tour/concurrency/2)
- [Go Concurrency Patterns: Pipelines](https://go.dev/blog/pipelines)
- [Go by Example: Channels](https://gobyexample.com/channels)
