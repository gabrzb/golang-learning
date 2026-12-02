# 10 Interfaces

```sh
go run ./10-interfaces
go test ./10-interfaces
```

- An interface is a set of methods. A type satisfies it by having those methods, with no declaration.
- Accept interfaces, return concrete types. Keep interfaces small: `io.Reader` has one method.
- `v, ok := x.(T)` asserts the concrete type. Without `ok` a wrong guess panics.
- `switch x := v.(type)` branches on the concrete type.
- `any` is an alias for `interface{}` and holds any value.
- `var _ Shape = Rect{}` makes the compiler check that `Rect` satisfies `Shape`.

## Links

- [A Tour of Go: Interfaces](https://go.dev/tour/methods/9)
- [Go by Example: Interfaces](https://gobyexample.com/interfaces)
- [Effective Go: Interfaces](https://go.dev/doc/effective_go#interfaces)
