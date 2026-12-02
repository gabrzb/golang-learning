# 12 Defer, Panic and Recover

`defer` schedules cleanup code. `panic` and `recover` handle situations that should never happen. You will use `defer` every day; `panic` and `recover` much less.

## defer

`defer` postpones a function call until the surrounding function returns, whether it returns normally, early or through a panic. Its main job is cleanup next to setup:

```go
f, err := os.Create(path)
if err != nil {
	return err
}
defer f.Close()
// work with f; Close runs when the function returns
```

You open and close in two adjacent lines, so adding an early `return` later cannot leak the file.

Three rules explain every `defer` puzzle, and `main.go` has one function per rule.

Deferred calls run in reverse order, last in first out. `deferOrder` defers three prints in a loop and they come out 2, 1, 0.

Arguments are evaluated at the `defer` line. In `deferArgs`, `x` is 1 when the `defer` runs, so it prints 1 even though `x` changes to 2 afterwards.

A deferred closure can read and change named results. `doubleOnReturn` returns 21, then the deferred function doubles it to 42. `writeFile` uses this to report an error from `Close`:

```go
func writeFile(path string) (err error) {
	f, err := os.Create(path)
	...
	defer func() { err = errors.Join(err, f.Close()) }()
	...
}
```

For a file you write, `Close` can fail when the last data reaches the disk. A bare `defer f.Close()` throws that error away.

## panic

`panic` stops the normal flow. Go runs the deferred calls of each function on the way up the stack, and if nothing stops it, the program crashes with a stack trace. The runtime panics on its own for things like an index out of range, a nil pointer dereference or an integer division by zero.

Use `panic` for programmer errors and impossible states. For anything that can go wrong in normal operation, such as a missing file, bad input or a network failure, return an error.

## recover

`recover` stops a panic, but only when you call it inside a deferred function. It returns the value passed to `panic`, or `nil` if nothing is panicking:

```go
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil
}
```

The typical place for this is a boundary: an HTTP server recovers so one bad request does not take down the whole server. `net/http` already does this for every handler.

## Run it

```sh
go run ./12-defer-panic-recover
go test ./12-defer-panic-recover
```

Before running, predict the output of `deferOrder` and `deferArgs`, then check.

## Further reading

- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Effective Go: Defer](https://go.dev/doc/effective_go#defer)
- [Go by Example: Recover](https://gobyexample.com/recover)
