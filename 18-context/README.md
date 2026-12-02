# 18 Context

When a user closes the browser tab, the server should stop the database query it started for that request. When a request takes too long, every goroutine working on it should give up. `context.Context` carries that "stop" signal, plus a deadline and a few request values, through every function involved in one piece of work.

## Deadlines and timeouts

You create a context from a parent. `context.Background()` is the root, an empty context that never cancels:

```go
ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
defer cancel()
```

After 50 milliseconds the context cancels itself. `cancel` lets you cancel it earlier, and you must call it once you are done, even if the timeout already fired, to free the timer. `defer cancel()` right after creating it covers every case.

## Respecting cancellation

A context does nothing by itself. Code that may wait or run for long must watch it. `ctx.Done()` returns a channel that closes on cancellation, so it fits in a `select` (lesson 16):

```go
func slowOperation(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

`ctx.Err()` tells you why it stopped: `context.DeadlineExceeded` for a timeout or `context.Canceled` for a call to `cancel`. Check them with `errors.Is`.

Standard library functions that do I/O accept a context too. `http.NewRequestWithContext` (lesson 24) and `db.QueryContext` stop when the context ends.

## Stopping goroutines

`WithCancel` gives you a context you cancel by hand. `produce` in `main.go` sends numbers forever, until its context ends:

```go
for i := 1; ; i++ {
	select {
	case out <- i:
	case <-ctx.Done():
		return
	}
}
```

Without the `ctx.Done()` case, the goroutine would block on its send forever once `main` stopped reading. Every goroutine you start needs a way to end, and a context is the standard one.

## Values

`context.WithValue` attaches a key and value, which any function down the call chain can read. Use it for data that belongs to the request, such as a request ID or the authenticated user. Do not use it to pass regular parameters; those belong in the function signature where readers can see them. Define your own key type so your keys cannot collide with another package's:

```go
type ctxKey string
const requestIDKey ctxKey = "requestID"
```

## Conventions

Pass the context as the first parameter and name it `ctx`. Do not store it in a struct. Pass it down to every function that might block. An HTTP server gives each request its own context through `r.Context()`, which cancels when the client disconnects.

## Run it

```sh
go run ./18-context
go test ./18-context
```

Change the timeout in `main` to 300 milliseconds. The slow operation now finishes in time and the "gave up" line disappears.

## Further reading

- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [context package](https://pkg.go.dev/context)
- [Go by Example: Context](https://gobyexample.com/context)
