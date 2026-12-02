# 09 Pointers

A pointer holds the memory address of a value. Go passes every argument by copying it, so pointers are how a function gets access to the caller's value instead of a copy.

## & and *

Two operators do all the work. `&x` gives you the address of `x`. `*p` follows a pointer to the value it points to, for reading or writing:

```go
x := 10
p := &x   // p has type *int
*p = 20   // writes to x
fmt.Println(x) // 20
```

The type `*int` reads "pointer to int".

## Why you need them

Without a pointer, a function receives a copy and its changes stay local:

```go
func incrementCopy(n int) { n++ }   // changes the copy
func increment(n *int)    { *n++ }  // changes the caller's value

n := 1
incrementCopy(n) // n is still 1
increment(&n)    // n is now 2
```

The same applies to structs. A function that should update a `User` takes a `*User`. For pointers to structs, Go follows the pointer for you, so you write `u.Score` instead of `(*u).Score`.

## nil

The zero value of a pointer is `nil`, meaning it points nowhere. Following a nil pointer crashes the program with a panic. When nil is a valid input, check for it, as `nameOf` does in `main.go`:

```go
func nameOf(u *User) string {
	if u == nil {
		return "<nobody>"
	}
	return u.Name
}
```

## Pointers to local variables are safe

In C, returning the address of a local variable is a bug. In Go it is normal:

```go
func newUser(name string) *User {
	u := User{Name: name}
	return &u
}
```

The compiler notices that `u` outlives the function and allocates it on the heap. The garbage collector frees it once nothing points to it. `new(T)` is another way to get a pointer to a fresh zero value.

## When to use a pointer

Use one when a function must change its argument, when a struct is large and copying it on every call costs something, or when you need "no value" to be possible (`nil`). For small values that you only read, pass them by value; the code stays simpler.

Slices, maps and channels already contain a pointer to their data inside. You pass them by value and the function still sees the same underlying data, so `*[]int` or `*map[string]int` are rare.

Go has no pointer arithmetic. You cannot add to an address to walk through memory, which removes a common source of bugs.

## Run it

```sh
go run ./09-pointers
```

Remove the `nil` check in `nameOf` and run it again to see what a nil pointer panic looks like.

## Further reading

- [A Tour of Go: Pointers](https://go.dev/tour/moretypes/1)
- [Go by Example: Pointers](https://gobyexample.com/pointers)
- [Go FAQ: When are function parameters passed by value?](https://go.dev/doc/faq#pass_by_value)
