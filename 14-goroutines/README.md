# 14 Goroutines

```sh
go run ./14-goroutines
go test -race ./14-goroutines   # -race needs cgo (a C compiler)
```

- `go f()` runs `f` in a new goroutine. Goroutines are cheap: thousands of them are normal.
- The program ends when `main` returns, even if goroutines are still running.
- `sync.WaitGroup` waits for a group of goroutines. Call `Add` before `go`, `Done` when finished, `Wait` to block.
- `wg.Go(f)` wraps all three steps.
- Since Go 1.22 each loop iteration gets a new variable, so closures in goroutines see the right value.
- Two goroutines writing the same variable cause a data race. Give each its own data, or use channels (lesson 15) or a mutex (lesson 17).

## Links

- [A Tour of Go: Goroutines](https://go.dev/tour/concurrency/1)
- [Go by Example: WaitGroups](https://gobyexample.com/waitgroups)
- [Data Race Detector](https://go.dev/doc/articles/race_detector)
