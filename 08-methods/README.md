# 08 Methods

A method is a function attached to a type. You declare it with a receiver, the value the method acts on, written before the method name:

```go
func (r Rect) Area() float64 {
	return r.Width * r.Height
}
```

You call it with a dot: `r.Area()`. Nothing else changes compared to a function. The receiver is a parameter with special syntax.

## Value receivers and pointer receivers

The receiver follows the same rule as any parameter: Go passes a copy. With a value receiver (`r Rect`), the method works on a copy, so it can read the fields but changes vanish when it returns.

To change the original, use a pointer receiver:

```go
func (r *Rect) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

r := Rect{Width: 2, Height: 3}
r.Scale(2) // r is now 4 x 6
```

You did not write `(&r).Scale(2)`. When `r` is a variable, Go takes its address for you.

Pick pointer receivers when the method changes state, when the struct is large enough that copying costs something, or when the struct holds something you must not copy, like a mutex. Once one method of a type needs a pointer receiver, give all of its methods pointer receivers, so the type behaves the same no matter which method you call.

## Encapsulation

`Account` in `main.go` keeps `balance` lowercase. Code in other packages cannot touch it and must go through `Deposit`, `Withdraw` and `Balance`. `Withdraw` returns an error instead of letting the balance go negative, so the type protects its own rules:

```go
if err := acc.Withdraw(150); err != nil {
	fmt.Println("withdraw failed:", err)
}
```

Unexported fields plus exported methods are how Go does what other languages do with `private`.

## Methods on any named type

Receivers are not limited to structs. Any type you declare in your package can have methods:

```go
type Celsius float64

func (c Celsius) Fahrenheit() float64 { ... }
```

The standard library does this a lot: `time.Duration` is an `int64` with methods like `Seconds()` and `String()`.

## Run it

```sh
go run ./08-methods
go test ./08-methods
```

Change `Scale` to a value receiver and run the tests. `TestScaleChangesOriginal` fails, which shows the copy in action.

## Further reading

- [A Tour of Go: Methods](https://go.dev/tour/methods/1)
- [Go FAQ: Should I define methods on values or pointers?](https://go.dev/doc/faq#methods_on_values_or_pointers)
- [Go by Example: Methods](https://gobyexample.com/methods)
