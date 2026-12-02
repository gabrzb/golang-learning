# 13 Generics

```sh
go run ./13-generics
go test ./13-generics
```

- Type parameters go in square brackets: `func Max[T cmp.Ordered](a, b T) T`.
- A constraint is an interface that limits which types `T` can be. `any` allows all of them.
- `~int` accepts `int` and any type defined on top of it, such as `type Cents int`.
- Go infers type arguments from the call in most cases: `Max(3, 7)`.
- Generic types work too: `type Stack[T any] struct{...}`.
- Reach for generics when you write the same code for several types. Interfaces still fit better when behavior differs per type.
- The standard library has generic helpers in `slices`, `maps` and `cmp`.

## Links

- [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics)
- [An Introduction to Generics](https://go.dev/blog/intro-generics)
- [Go by Example: Generics](https://gobyexample.com/generics)
