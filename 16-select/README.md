# 16 Select

```sh
go run ./16-select
```

- `select` waits on several channel operations and runs one that is ready. If several are ready, it picks one at random.
- `case <-time.After(d)` adds a timeout.
- A `default` case runs when nothing else is ready, so the select never blocks.
- A `for { select { ... } }` loop handles events until a stop channel fires. Lesson 18 replaces the stop channel with `ctx.Done()`.
- Stop tickers with `ticker.Stop()` when you finish with them.

## Links

- [A Tour of Go: Select](https://go.dev/tour/concurrency/5)
- [Go by Example: Select](https://gobyexample.com/select)
- [Go by Example: Timeouts](https://gobyexample.com/timeouts)
