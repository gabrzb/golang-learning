# 5. Interfaces and generics

Two ways to write code that works with more than one type. An interface asks what a value can do, and the answer is found while the program runs. A type parameter asks which type it is, and the compiler settles it.

## Notes

1. [Interfaces](01-interfaces.md): behavior in common, without declaring it
2. [Generics](02-generics.md): one function, many types

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/05-interfaces-and-generics/README.md).

**A**

```go
type Dog struct{}

func (d *Dog) Speak() string { return "woof" }

type Speaker interface{ Speak() string }

var s Speaker = Dog{}
fmt.Println(s.Speak())
```

**B**

```go
var v any = 3
text, ok := v.(string)
fmt.Printf("%q %v\n", text, ok)
```

**C**

```go
func Double[T int | float64](n T) T { return n * 2 }

type Age int
fmt.Println(Double(Age(20)))
```

## Exercises

There are four exercises in [exercises.go](exercises.go). In the last one, you choose the fields of the type.

```bash
go test ./stages/05-interfaces-and-generics
go test ./stages/05-interfaces-and-generics -run Ex1   # only the first one
```

## Further reading

- [A Tour of Go: Interfaces](https://go.dev/tour/methods/9)
- [Effective Go: Interfaces](https://go.dev/doc/effective_go#interfaces)
- [Go by Example: Interfaces](https://gobyexample.com/interfaces)
- [Tutorial: Getting started with generics](https://go.dev/doc/tutorial/generics)
- [An Introduction to Generics](https://go.dev/blog/intro-generics)
- [When To Use Generics](https://go.dev/blog/when-generics)
