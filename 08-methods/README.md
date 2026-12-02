# 08 Methods

```sh
go run ./08-methods
go test ./08-methods
```

- A method is a function with a receiver: `func (r Rect) Area() float64`.
- A value receiver works on a copy. A pointer receiver (`*Rect`) can change the original.
- Pick pointer receivers when the method mutates state or the struct is large. Keep all methods of a type on the same kind of receiver.
- You can add methods to any named type in your package, such as `type Celsius float64`.

## Links

- [A Tour of Go: Methods](https://go.dev/tour/methods/1)
- [Go by Example: Methods](https://gobyexample.com/methods)
- [Go FAQ: value or pointer receiver?](https://go.dev/doc/faq#methods_on_values_or_pointers)
