# 13 Generics

Before generics, a function that summed numbers needed one version per type: `SumInts`, `SumFloats`, and so on. Generics let you write the function once with a type parameter and let the compiler fill in the type at each call.

## Type parameters

Type parameters go in square brackets before the regular parameters:

```go
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

Max(3, 7)           // T is int
Max("apple", "pear") // T is string
```

You rarely write the type at the call site. Go infers it from the arguments. You can write it explicitly, `Max[float64](1, 2.5)`, when inference cannot decide.

## Constraints

`T` cannot be any type here, because `>` only works on ordered types. The part after `T`, `cmp.Ordered`, is a constraint: an interface that lists what `T` may be. The compiler then lets you use only the operations every allowed type supports.

You can write your own constraint by listing types:

```go
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](nums []T) T { ... }
```

The `~` matters. `~int` means "int, or any type whose underlying type is int". Without it, `Sum([]Cents{100, 250})` would fail to compile, because `Cents` is its own type even though it is built on `int`.

`any` is the loosest constraint. `Map` and `Filter` use it because they never operate on the values, only pass them to your function:

```go
func Map[T, U any](items []T, f func(T) U) []U
```

## Generic types

Types can have type parameters too. `Stack[T]` stores values of one type and gives you type-safe `Push` and `Pop`:

```go
var s Stack[string]
s.Push("a")
v, ok := s.Pop() // v is a string, no type assertion needed
```

`Pop` must return something when the stack is empty. `var zero T` gives the zero value of whatever `T` is, which is the standard trick for that.

## When to use generics

Use them when you write the same code for several types and the code does not care what the type is: containers, and helpers over slices, maps and channels. The `slices`, `maps` and `cmp` packages are built this way, so check them before writing your own.

When each type should behave differently, an interface fits better (lesson 10). A good test: if your generic function needs a type switch inside, you probably wanted an interface.

## Run it

```sh
go run ./13-generics
go test ./13-generics
```

Remove the `~` from `~int` in `Number` and run it. The compiler error on `Cents` shows what `~` does.

## Further reading

- [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics)
- [An Introduction to Generics](https://go.dev/blog/intro-generics)
- [When To Use Generics](https://go.dev/blog/when-generics)
