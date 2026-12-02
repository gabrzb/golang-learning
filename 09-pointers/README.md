# 09 Pointers

```sh
go run ./09-pointers
```

- `&x` returns the address of `x`. `*p` reads or writes the value it points to.
- Go passes arguments by value. A pointer argument lets a function change the caller's data.
- `u.Name` works on a `*User`. Go dereferences for you.
- A nil pointer panics on dereference. Check `p == nil` when nil is possible.
- Go has no pointer arithmetic, and returning `&local` is safe.
- Slices, maps and channels already hold references inside, so you rarely need pointers to them.

## Links

- [A Tour of Go: Pointers](https://go.dev/tour/moretypes/1)
- [Go by Example: Pointers](https://gobyexample.com/pointers)
