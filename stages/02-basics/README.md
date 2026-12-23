# 2. Basics

Variables, types, decisions, loops and functions. Most of it will look familiar from other languages, so pay attention to what differs: zero values, a `switch` that doesn't fall through, a single loop keyword and functions that return several values.

## Notes

1. [Variables and Types](01-variables-types.md): `var`, `:=`, zero values, constants, numbers and text
2. [Control Flow](02-control-flow.md): `if`, `switch`, `for` and labels
3. [Functions](03-functions.md): multiple returns, variadic functions and closures

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/02-basics/README.md).

**A**

```go
x := 1
if true {
	x := 2
	x++
}
fmt.Println(x)
```

**B**

```go
text := "é"
fmt.Println(len(text), len([]rune(text)))
```

**C**

```go
count := 10
fmt.Println("done")
```

## Exercises

There are five functions in [exercises.go](exercises.go). The last one returns a closure.

```bash
go test ./stages/02-basics
go test ./stages/02-basics -run Ex1   # only the first one
```

## Further reading

- [A Tour of Go: Basics](https://go.dev/tour/basics/8)
- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [Go by Example: Variables](https://gobyexample.com/variables)
- [A Tour of Go: Flow control](https://go.dev/tour/flowcontrol/1)
- [Effective Go: Control structures](https://go.dev/doc/effective_go#control-structures)
- [Go by Example: Switch](https://gobyexample.com/switch)
- [A Tour of Go: Functions](https://go.dev/tour/basics/4) and [function closures](https://go.dev/tour/moretypes/25)
- [Go by Example: Multiple Return Values](https://gobyexample.com/multiple-return-values)
- [Go by Example: Closures](https://gobyexample.com/closures)
