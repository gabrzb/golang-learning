# Interfaces

An interface describes behavior: a list of methods. Any type that has those methods satisfies the interface, without declaring it. This one rule shapes how Go programs are built.

## Implicit satisfaction

```go
type Shape interface {
	Area() float64
	Perimeter() float64
}
```

`Rect` and `Circle` in [`main.go`](examples/01-interfaces/main.go) each have `Area` and `Perimeter` methods. Neither mentions `Shape`, yet both are shapes, and a function can accept either one:

```go
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}
```

Because satisfaction is implicit, you can define an interface after the types exist, even for types in packages you do not own. The usual Go style is for the code that uses an interface to define it, with only the methods it needs.

Small interfaces are the norm. `io.Reader` has a single method, `Read`, and files, network connections, HTTP bodies and strings all satisfy it. The [I/O and Files](../08-files-and-json/01-io-files.md) note builds on that.

`fmt.Stringer` is another one-method interface. `Circle` has a `String()` method, so `fmt.Println` uses it when printing a circle.

## Checking at compile time

Since nothing declares "Rect implements Shape", a typo in a method name would go unnoticed until you used `Rect` as a `Shape`. This line in [`main.go`](examples/01-interfaces/main.go) forces the check at compile time:

```go
var _ Shape = Rect{}
```

## Pointer receivers and method sets

Pointer receivers and interfaces combine in a way that trips up nearly everyone once. `Square` in [`main.go`](examples/01-interfaces/main.go) declares its methods with pointer receivers:

```go
func (s *Square) Area() float64 { return s.Side * s.Side }
```

The set of methods a type has is called its method set. Methods with a `*Square` receiver belong to the method set of `*Square`, not of `Square`. So a `*Square` satisfies `Shape`, and a `Square` value does not:

```go
var a Shape = &Square{Side: 2} // works
var b Shape = Square{Side: 2}  // compile error: Square does not implement Shape
                               // (method Area has pointer receiver)
```

Calling `sq.Area()` on a `Square` variable works, because Go takes the address for you (the [Methods](../04-structs-and-pointers/02-methods.md) note). Storing it in an interface is different: the interface keeps a copy, and changing a copy through a pointer method would surprise you, so Go refuses.

When you see that error, store a pointer in the interface (`&Square{...}`), or switch the methods to value receivers if they never modify the value. Methods with value receivers belong to both `T` and `*T`, which is why `Rect` works either way.

## Getting the concrete type back

An interface value holds a concrete value inside. A type assertion pulls it out:

```go
var s Shape = Circle{R: 2}
c, ok := s.(Circle)
```

If `s` does not hold a `Circle`, `ok` is false. Without the `ok`, a wrong guess panics.

When there are several possible types, a type switch reads better:

```go
switch x := v.(type) {
case int:
	fmt.Println("int, doubled:", x*2)
case string:
	fmt.Println("string of length", len(x))
case Shape:
	fmt.Println("a shape with area", x.Area())
}
```

Inside each case, `x` has that case's type.

## any

`any` is an alias for `interface{}`, the interface with no methods. Every type satisfies it, so it can hold anything. It is useful at the edges, for example when decoding JSON of unknown shape (the [JSON](../08-files-and-json/02-json.md) note). Inside your own code, prefer a real interface or generics (the [Generics](02-generics.md) note), because `any` throws away the type information the compiler could check for you.

## Run it

```sh
go run ./stages/05-interfaces-and-generics/examples/01-interfaces
go test ./stages/05-interfaces-and-generics/examples/01-interfaces
```

Add a `Triangle` type with both methods and put it in the `shapes` slice. `TotalArea` handles it without any change.

Then change `&Square{Side: 2}` in `shapes` to `Square{Side: 2}` and read the compiler error.

Next: [Generics](02-generics.md)
