# 06 Maps

```sh
go run ./06-maps
go test ./06-maps
```

- `map[K]V` stores key/value pairs. Keys must be comparable (`==`).
- `v, ok := m[k]` tells you if the key exists.
- `delete(m, k)` removes a key. Deleting a missing key does nothing.
- Iteration order changes between runs. Sort the keys with `slices.Sorted(maps.Keys(m))` when you need order.
- A nil map reads fine but panics on write. Create maps with `make` or a literal.

## Links

- [A Tour of Go: Maps](https://go.dev/tour/moretypes/19)
- [Go maps in action](https://go.dev/blog/maps)
- [maps package](https://pkg.go.dev/maps)
