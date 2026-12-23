# 14. Logging and time

Two packages that every service uses. Logs with keys and values can be searched, and the `time` package avoids the mistakes that come from treating dates as text.

## Notes

1. [Structured Logging with slog](01-logging-slog.md): logs with keys, levels and handlers
2. [Time](02-time.md): durations, formats and time zones

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/14-logging-and-time/README.md).

**A**

```go
t := time.Date(2026, 1, 31, 0, 0, 0, 0, time.UTC)
fmt.Println(t.AddDate(0, 1, 0).Format("2006-01-02"))
```

**B**

```go
a := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
b := a.In(time.FixedZone("BRT", -3*60*60))
fmt.Println(a == b, a.Equal(b))
```

## Exercises

There are three exercises in [exercises.go](exercises.go).

```bash
go test ./stages/14-logging-and-time
go test ./stages/14-logging-and-time -run Ex1   # only the first one
```

## Further reading

- [Structured Logging with slog](https://go.dev/blog/slog)
- [log/slog package](https://pkg.go.dev/log/slog)
- [A Guide to Writing slog Handlers](https://github.com/golang/example/tree/master/slog-handler-guide)
- [time package](https://pkg.go.dev/time), the constants section lists every layout
- [Go by Example: Time Formatting / Parsing](https://gobyexample.com/time-formatting-parsing)
- [Go by Example: Time](https://gobyexample.com/time)

After this stage, build the final project: the [HTTP server](../../projects/04-http-server/README.md).
