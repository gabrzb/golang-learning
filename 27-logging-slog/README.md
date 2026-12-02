# 27 Structured Logging with slog

`log.Printf("user %d signed in after %v", id, elapsed)` produces a sentence. A person can read it, but a log tool cannot answer "show me every sign-in slower than one second" without parsing English. Structured logging writes the same event as a message plus named fields. Go's standard library does this with `log/slog`.

## Messages and attributes

Each call takes a message and then key-value pairs:

```go
text.Info("user signed in", "user_id", 42, "elapsed", 150*time.Millisecond)
```

`text` is a logger with a text handler (more on handlers below), and it prints:

```
time=... level=INFO msg="user signed in" user_id=42 elapsed=150ms
```

Keep the message constant and put everything that varies into attributes. Then you can search for one message and filter by any field.

The pairs must alternate key, value. If you forget a key, slog prints the value under `!BADKEY`. `go vet` catches most of these. For extra safety, use typed attributes, which cannot get out of step:

```go
logger.Warn("slow query", slog.Duration("took", 2*time.Second), slog.String("table", "orders"))
```

## Levels

slog has four levels: `Debug`, `Info`, `Warn` and `Error`. A handler drops everything below its minimum level, which is `Info` by default. That is why `text.Debug(...)` in `main.go` prints nothing, while the JSON logger, created with `Level: slog.LevelDebug`, shows its debug line.

Use `Debug` for detail you need only while investigating, `Info` for normal events, `Warn` for something unexpected that the program handled, and `Error` for failures someone should look at.

## Handlers

A `Logger` formats nothing by itself. It passes each record to a handler, which decides the output format and destination. The standard library ships two:

```go
slog.New(slog.NewTextHandler(os.Stdout, nil)) // key=value, for terminals
slog.New(slog.NewJSONHandler(os.Stdout, nil)) // one JSON object per line, for log tools
```

Values render differently per handler. A `time.Duration` prints as `2s` in text and as `2000000000` (nanoseconds) in JSON, which is a number log tools can compare.

A common setup uses text during development and JSON in production, chosen at startup. Code that logs does not change, because it only sees the `*slog.Logger`.

`newLogger` takes an `io.Writer`, not a file name. The tests pass a `bytes.Buffer` and inspect what got logged, the same trick as `countLines` in lesson 21.

## Context on every line

`With` returns a new logger that adds fixed attributes to every message:

```go
reqLogger := logger.With("request_id", "req-7", "method", "GET")
reqLogger.Info("handling request")
reqLogger.Error("request failed", "err", err)
```

In an HTTP server you create one per request, in middleware, and every line that request produces carries its ID. When something fails, you filter by `request_id` and see the whole story. `slog.Group` nests related attributes under a single key, like `db.host` and `db.pool`.

## Keeping secrets out

Logging a whole struct is convenient and dangerous: one day someone adds a `Password` field and it ends up in your logs. A type can implement `slog.LogValuer` to control its own output:

```go
func (u User) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("id", u.ID),
		slog.String("email", u.Email),
	)
}
```

slog calls `LogValue` before writing, so only `id` and `email` appear. `TestUserLogValueHidesPassword` makes sure it stays that way.

## The default logger

The package-level functions, `slog.Info` and friends, use a default logger. `slog.SetDefault(logger)` replaces it, and also redirects the older `log` package through your handler. Call it once in `main`. The HTTP lessons (23 and 24) still use `log`; after `SetDefault`, their output would come out as JSON too.

## Run it

```sh
go run ./27-logging-slog
go test ./27-logging-slog
```

Delete the `LogValue` method and run it again. The password shows up in the output, and the test fails.

## Further reading

- [Structured Logging with slog](https://go.dev/blog/slog)
- [log/slog package](https://pkg.go.dev/log/slog)
- [A Guide to Writing slog Handlers](https://github.com/golang/example/tree/master/slog-handler-guide)
