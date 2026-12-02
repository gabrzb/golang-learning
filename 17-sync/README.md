# 17 Sync

Channels move data between goroutines. Sometimes, though, several goroutines need to read and update the same piece of state, like a counter or a cache. The `sync` package gives you the locks for that.

## The problem

`c.n++` looks like one step, but the CPU reads `n`, adds one and writes it back. If two goroutines do that at the same time, both can read 5 and both write 6, and one increment disappears. Run 1000 goroutines and you might end with 947.

## Mutex

A `sync.Mutex` lets one goroutine at a time into a section of code. Others calling `Lock` wait until the holder calls `Unlock`:

```go
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}
```

Three habits keep mutex code correct. Put the mutex in the struct, next to the fields it guards. Pair `Lock` with `defer Unlock` so every return path releases it. Use pointer receivers, because copying a struct copies its mutex, and the copy guards nothing. `go vet` warns you when you copy one.

The zero value of `Mutex` is an unlocked mutex, so `var c Counter` is ready to use.

## RWMutex

A cache gets read far more often than written. With a plain mutex, readers would wait for each other for no reason. `sync.RWMutex` has two kinds of lock: `RLock` for readers, which many goroutines can hold at once, and `Lock` for writers, which excludes everyone:

```go
func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	...
}
```

## Atomics

For a single number or flag, `sync/atomic` is simpler and faster than a mutex:

```go
var hits atomic.Int64
hits.Add(1)
hits.Load()
```

Once the state grows beyond one value, go back to a mutex; combining several atomics correctly is hard.

## Once

Some setup should happen a single time, even if many goroutines ask for it at once: loading configuration, opening a connection pool. `sync.OnceValue` wraps a function so that the first call runs it and every later call returns the same result:

```go
var loadConfig = sync.OnceValue(func() string {
	return "config-v1"
})
```

`sync.Once` and `sync.OnceFunc` do the same for functions that return nothing.

## Channel or mutex?

Use a channel when you hand data from one goroutine to another and the receiver takes ownership. Use a mutex when several goroutines share state that stays in one place. Both are idiomatic Go; pick the one that makes the code shorter.

## Run it

```sh
go run ./17-sync
go test ./17-sync
go test -race ./17-sync   # needs cgo (a C compiler)
```

Remove the `Lock` and `Unlock` lines from `Inc` and run the tests a few times, with `-race` if you can. The count comes out wrong.

## Further reading

- [A Tour of Go: sync.Mutex](https://go.dev/tour/concurrency/9)
- [sync package](https://pkg.go.dev/sync)
- [Go Wiki: Use a sync.Mutex or a channel?](https://go.dev/wiki/MutexOrChannel)
