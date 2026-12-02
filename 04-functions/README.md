# 04 Functions

```sh
go run ./04-functions
go test ./04-functions
```

- A function can return several values: `func divide(a, b int) (int, error)`.
- Named results become local variables. A bare `return` returns them.
- `func sum(nums ...int)` accepts any number of arguments. Call it with `sum(s...)` to spread a slice.
- Functions are values: assign them, pass them, return them.
- A closure captures variables from its surrounding function and keeps them alive between calls.

## Links

- [A Tour of Go: Functions](https://go.dev/tour/basics/4)
- [Go by Example: Closures](https://gobyexample.com/closures)
- [Go by Example: Variadic Functions](https://gobyexample.com/variadic-functions)
