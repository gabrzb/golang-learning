# 02 Variables and Types

Go is statically typed: every variable has a type the compiler knows, and that type never changes. This lesson shows the two ways to declare variables, what they hold before you assign anything, and how Go treats numbers and text.

## Declaring variables

The long form names the type:

```go
var age int
var name string
```

You did not assign a value, yet both variables are ready to use. Go gives every type a zero value: `0` for numbers, `""` for strings, `false` for booleans and `nil` for pointers, slices, maps, channels and interfaces. Uninitialized memory does not exist in Go, which removes a whole class of bugs.

Inside functions you will use the short form most of the time:

```go
city := "Lisbon"
count := 3
```

`:=` declares the variable and infers its type from the value. `count` becomes an `int`, `0.75` becomes a `float64`. You cannot use `:=` at package level; there you write `var`.

## No implicit conversions

Many languages let you multiply an int by a float. Go refuses:

```go
total := count * ratio          // compile error: mismatched types int and float64
total := float64(count) * ratio // you state the conversion
```

The rule feels strict at first. It pays off when you read code later, because every conversion is visible.

Go also has sized integers (`int8`, `int32`, `uint64`...). They wrap around on overflow without any warning, as the `int8` example in `main.go` shows: `127 + 1` becomes `-128`. Use plain `int` unless a format or protocol demands a size.

## Constants and iota

`const` declares values the compiler fixes at build time. Inside a `const` block, `iota` starts at 0 and grows by one per line, which gives you simple enumerations:

```go
type Weekday int

const (
	Sunday Weekday = iota // 0
	Monday                // 1
	Tuesday               // 2
)
```

## Strings, bytes and runes

A Go string is a read-only sequence of bytes, encoded in UTF-8. `len("café")` returns 5, because `é` takes two bytes. When you `range` over a string, Go decodes it and hands you runes (Unicode code points) with their byte offsets:

```go
for i, r := range "café" {
	fmt.Printf("%d:%c ", i, r) // 0:c 1:a 2:f 3:é
}
```

`byte` is another name for `uint8`, and `rune` for `int32`. Count characters with `utf8.RuneCountInString`, not `len`.

## Run it

```sh
go run ./02-variables-types
```

Change `small` in `main.go` to an `int16` and run it again to see the overflow disappear.

## Further reading

- [A Tour of Go: Basics](https://go.dev/tour/basics/8)
- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
- [Go by Example: Variables](https://gobyexample.com/variables)
