# 18 Context

```sh
go run ./18-context
go test ./18-context
```

- `context.Context` carries a deadline, a cancel signal and request-scoped values across function calls and goroutines.
- Pass it as the first parameter, named `ctx`. Do not store it in a struct.
- `WithTimeout` and `WithDeadline` cancel after a time limit. `WithCancel` gives you a `cancel` function.
- Call `cancel` when you finish, usually with `defer cancel()`.
- Long-running code watches `<-ctx.Done()` in a `select` and returns `ctx.Err()`.
- `WithValue` is for request data like trace IDs. Use your own key type to avoid collisions.
- HTTP servers give each request a context: `r.Context()` (lesson 23).

## Links

- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
- [Go by Example: Context](https://gobyexample.com/context)
- [context package](https://pkg.go.dev/context)
