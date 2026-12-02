# 28 Time

Almost every program touches time: timeouts, timestamps in logs, dates in an API, "created 3 days ago". The `time` package covers all of it with two main types, `time.Duration` and `time.Time`, and one formatting rule that looks strange until it clicks.

## Durations

A `time.Duration` is an `int64` counting nanoseconds. You build one by multiplying the unit constants:

```go
d := 90 * time.Minute
fmt.Println(d)         // 1h30m0s
fmt.Println(d.Hours()) // 1.5
```

`time.ParseDuration("1m30s")` reads one from text, which helps with config files and flags. You have used durations since lesson 14 in `time.Sleep`, timeouts and tickers.

A plain number is not a duration with a unit. `time.Sleep(5)` sleeps five nanoseconds. Write `5 * time.Second`.

## Instants

A `time.Time` is a point in time plus a location. `time.Now()` gives the current one, `time.Date(...)` builds a specific one.

Arithmetic comes in two flavors. `Add` and `Sub` work with exact durations. `AddDate` works in calendar units, and it normalizes impossible dates:

```go
jan31 := time.Date(2024, time.January, 31, 9, 0, 0, 0, time.UTC)
jan31.AddDate(0, 1, 0) // March 2: "February 31" rolls over
```

Compare instants with `Before`, `After` and `Equal`. To measure how long something took, use `time.Since(start)`. `time.Now()` carries a reading from the monotonic clock, which never jumps when the system clock gets adjusted, and `Since` uses it.

## Formatting with the reference time

Most languages format dates with codes like `YYYY-MM-DD`. Go uses an example date instead. You write how this one moment should look, and Go applies the same shape to your time:

```
Mon Jan 2 15:04:05 MST 2006
 │   │  │  │  │  │   │   └ year   2006
 │   │  │  │  │  │   └ zone       MST
 │   │  │  │  │  └ second         05
 │   │  │  │  └ minute            04
 │   │  │  └ hour (24h)           15
 │   │  └ day                     2 or 02
 │   └ month                      Jan, January, 1 or 01
 └ weekday                        Mon or Monday
```

The numbers count up: month 1, day 2, hour 3 (15 in 24-hour form), minute 4, second 5, year 6 (2006), zone 7 (MST is UTC−7). Once you remember "1 2 3 4 5 6 7", you can write any layout:

```go
t.Format("2006-01-02")         // 2024-03-09
t.Format("02/01/2006 15:04")   // 09/03/2024 14:05
t.Format("Monday, January 2")  // Saturday, March 9
```

Standard layouts exist as constants: `time.RFC3339`, `time.DateOnly`, `time.DateTime`, `time.Kitchen`. Use `RFC3339` for anything a machine reads; JSON encoding of `time.Time` uses it (lesson 22).

The classic bug is writing another language's format. `t.Format("YYYY-MM-DD")` prints `YYYY-MM-DD`, because those letters mean nothing to Go. `main.go` shows it.

`time.Parse` uses the same layouts in reverse. If the text has no zone, the result is in UTC.

## Time zones

A `time.Time` represents one instant. Its location decides only how it displays:

```go
inSP := t.In(saoPaulo)   // 11:05 -03
inTokyo := t.In(tokyo)   // 23:05 JST
inSP.Equal(inTokyo)      // true: same instant
inSP == inTokyo          // false: == also compares the location
```

Use `Equal` to compare times, never `==`. Some zones have no abbreviation in the database, so Go prints the offset, as `-03` shows for São Paulo.

`time.LoadLocation` reads zone data from the operating system. Some machines, including some Windows setups and minimal containers, lack it. The blank import `_ "time/tzdata"` embeds the data in the binary, about 450 KB, so the program works anywhere.

When a user types "10:00" and means their local time, parse with `time.ParseInLocation(layout, text, loc)`. A good habit for storage: convert to UTC, and convert to a local zone only for display.

## Testable time

`Age` takes `now` as a parameter instead of calling `time.Now()` inside. A test can then check the day before a birthday, the birthday itself and leap-day cases, and the answers never change. Code that calls `time.Now()` deep inside gives different results every day, which makes it hard to test. Pass the time in, or pass a function that returns it.

## Run it

```sh
go run ./28-time
go test ./28-time
```

Write a function that formats a `time.Duration` as "3 days ago" or "5 minutes ago", and give it a table-driven test.

## Further reading

- [time package](https://pkg.go.dev/time), the constants section lists every layout
- [Go by Example: Time Formatting / Parsing](https://gobyexample.com/time-formatting-parsing)
- [Go by Example: Time](https://gobyexample.com/time)
