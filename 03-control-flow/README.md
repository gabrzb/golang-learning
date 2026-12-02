# 03 Control Flow

Go has three control structures: `if`, `switch` and `for`. There is no `while`, no `do`, no ternary operator. Fewer keywords means you read the same few shapes everywhere.

## if

Go drops the parentheses around the condition and always requires braces:

```go
if n%2 == 0 {
	fmt.Println("even")
} else {
	fmt.Println("odd")
}
```

An `if` can start with a short statement, separated by a semicolon. You will see this shape all over Go code, because it keeps a variable scoped to the check that uses it:

```go
if v, err := strconv.Atoi("42"); err != nil {
	fmt.Println("parse error:", err)
} else {
	fmt.Println("parsed:", v)
}
// v and err do not exist here
```

## switch

A Go `switch` stops after the matching case. You do not write `break`. One case can match several values:

```go
switch day {
case "sat", "sun":
	fmt.Println("weekend")
default:
	fmt.Println("weekday")
}
```

Leave out the value and each case becomes a boolean condition. Go programmers use this instead of long `if / else if` chains:

```go
switch {
case temp < 10:
	fmt.Println("cold")
case temp < 25:
	fmt.Println("mild")
default:
	fmt.Println("hot")
}
```

If you want C-style fall through, write `fallthrough` at the end of a case. You will rarely need it.

## for

`for` covers every kind of loop. The form changes with what you put after the keyword:

```go
for i := 0; i < 3; i++ {}     // classic three-part loop
for n < 100 {}                // condition only: a while loop
for {}                        // no condition: loops until break or return
for i := range 3 {}           // counts 0, 1, 2
for i, v := range items {}    // index and value of a slice
```

When loops nest, `break` and `continue` act on the innermost one. A label lets you target an outer loop instead. `main.go` uses `continue outer` and `break outer` to show the difference.

## Run it

```sh
go run ./03-control-flow
```

Try turning the `temp` switch in `main.go` into an `if / else if` chain and compare how they read.

## Further reading

- [A Tour of Go: Flow control](https://go.dev/tour/flowcontrol/1)
- [Effective Go: Control structures](https://go.dev/doc/effective_go#control-structures)
- [Go by Example: Switch](https://gobyexample.com/switch)
