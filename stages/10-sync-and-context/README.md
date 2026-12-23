# 10. Sync and context

Channels pass data from one goroutine to another. When several of them need the same data, a mutex protects it. When they all need to stop, a context tells them.

## Notes

1. [Sync](01-sync.md): mutexes, `Once` and atomics
2. [Context](02-context.md): cancellation, deadlines and values

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/10-sync-and-context/README.md).

**A**

```go
ctx, cancel := context.WithCancel(context.Background())
cancel()
fmt.Println("still here", ctx.Err())
```

**B**

```go
var once sync.Once
for i := range 3 {
	once.Do(func() { fmt.Println("run", i) })
}
```

## Exercises

There are three exercises in [exercises.go](exercises.go). If you have a C compiler, add `-race` to the command: it finds unprotected access that the tests alone may miss.

```bash
go test ./stages/10-sync-and-context
go test ./stages/10-sync-and-context -run Ex1   # only the first one
```

## Further reading

- [A Tour of Go: sync.Mutex](https://go.dev/tour/concurrency/9)
- [sync package](https://pkg.go.dev/sync)
- [Go Wiki: Use a sync.Mutex or a channel?](https://go.dev/wiki/MutexOrChannel)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [context package](https://pkg.go.dev/context)
- [Go by Example: Context](https://gobyexample.com/context)
