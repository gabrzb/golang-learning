# 02 Variables and Types

```sh
go run ./02-variables-types
```

- `var x int` declares a variable with its zero value: `0`, `""`, `false` or `nil`.
- `x := 10` declares and infers the type. It works only inside functions.
- Go converts between types only when you ask: `float64(n)`.
- `const` values are fixed at compile time. `iota` numbers constants in a block.
- A `string` holds immutable bytes. `len` returns bytes. `range` returns runes.

## Links

- [A Tour of Go: Basics](https://go.dev/tour/basics/8)
- [Go by Example: Variables](https://gobyexample.com/variables)
- [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings)
