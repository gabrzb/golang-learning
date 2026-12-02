# 17 Sync

```sh
go run ./17-sync
go test -race ./17-sync   # -race needs cgo (a C compiler)
```

- `sync.Mutex` lets one goroutine at a time into a critical section. Pair `Lock` with `defer Unlock`.
- `sync.RWMutex` allows many readers or one writer. It helps when reads far outnumber writes.
- Put the mutex next to the data it guards, inside the struct. Never copy a struct that holds a mutex; use pointer receivers.
- `sync/atomic` types (`atomic.Int64`) handle single counters and flags without a lock.
- `sync.Once`, `sync.OnceValue` and `sync.OnceFunc` run setup code a single time.
- `sync.WaitGroup` waits for goroutines (lesson 14).
- Pick channels to pass ownership of data, and mutexes to guard shared state.

## Links

- [A Tour of Go: sync.Mutex](https://go.dev/tour/concurrency/9)
- [Go by Example: Mutexes](https://gobyexample.com/mutexes)
- [sync package](https://pkg.go.dev/sync)
