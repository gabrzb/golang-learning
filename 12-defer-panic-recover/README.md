# 12 Defer, Panic and Recover

```sh
go run ./12-defer-panic-recover
go test ./12-defer-panic-recover
```

- `defer f()` runs `f` when the surrounding function returns. Several defers run in reverse order.
- Go evaluates deferred arguments at the `defer` line.
- Put `defer f.Close()` right after a successful open, so cleanup sits next to the setup.
- A deferred closure can change named results.
- `panic` stops normal flow and runs deferred calls on the way up. Reserve it for bugs and impossible states. Return errors for expected failures.
- `recover()` inside a deferred function stops a panic and returns its value.

## Links

- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Go by Example: Defer](https://gobyexample.com/defer)
- [Go by Example: Recover](https://gobyexample.com/recover)
