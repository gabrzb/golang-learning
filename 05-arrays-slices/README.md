# 05 Arrays and Slices

```sh
go run ./05-arrays-slices
```

- An array has a fixed length that belongs to its type. Assigning it copies all elements.
- A slice points to an array and stores a length and a capacity. Most Go code uses slices.
- `append` may allocate a new array when capacity runs out, so write `s = append(s, x)`.
- `s[a:b]` shares memory with `s`. Use `copy` or `slices.Clone` for an independent copy.
- The `slices` package has `Sort`, `Contains`, `Index`, `Max` and more.

## Links

- [A Tour of Go: Slices](https://go.dev/tour/moretypes/7)
- [Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- [slices package](https://pkg.go.dev/slices)
