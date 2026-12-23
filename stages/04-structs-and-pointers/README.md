# 4. Structs and pointers

Go has no classes. A struct groups the data, methods give it behavior, and pointers decide whether a function works on your value or on a copy.

## Notes

1. [Structs](01-structs.md): grouping fields, embedding and copies
2. [Methods](02-methods.md): value and pointer receivers
3. [Pointers](03-pointers.md): `&`, `*` and nil

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/04-structs-and-pointers/README.md).

**A**

```go
type Counter struct{ n int }

func (c Counter) Inc() { c.n++ }

c := Counter{}
c.Inc()
fmt.Println(c.n)
```

**B**

```go
type User struct{ Name string }
users := []User{{"Ana"}}
for _, u := range users {
	u.Name = "Bia"
}
fmt.Println(users[0].Name)
```

**C**

```go
type Point struct{ X, Y int }
a, b := &Point{1, 2}, &Point{1, 2}
fmt.Println(a == b, *a == *b)
```

## Exercises

There are four exercises in [exercises.go](exercises.go). In the second one you also need to change the signature.

```bash
go test ./stages/04-structs-and-pointers
go test ./stages/04-structs-and-pointers -run Ex1   # only the first one
```

## Further reading

- [A Tour of Go: Structs](https://go.dev/tour/moretypes/2)
- [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding)
- [Go by Example: Struct Embedding](https://gobyexample.com/struct-embedding)
- [A Tour of Go: Methods](https://go.dev/tour/methods/1)
- [Go FAQ: Should I define methods on values or pointers?](https://go.dev/doc/faq#methods_on_values_or_pointers)
- [Go by Example: Methods](https://gobyexample.com/methods)
- [A Tour of Go: Pointers](https://go.dev/tour/moretypes/1)
- [Go by Example: Pointers](https://gobyexample.com/pointers)
- [Go FAQ: When are function parameters passed by value?](https://go.dev/doc/faq#pass_by_value)

After this stage, build the first project: the [guessing game](../../projects/01-guessing-game/README.md).
