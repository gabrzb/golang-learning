# 3. Collections

Slices and maps hold almost all the data of a Go program. Both are small values that point to data stored elsewhere, and that explains most of the surprises: copying a slice doesn't copy its items.

## Notes

1. [Arrays and Slices](01-arrays-slices.md): fixed and growing lists, `append` and shared memory
2. [Maps](02-maps.md): finding by key, missing keys and iteration order

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/03-collections/README.md).

**A**

```go
a := []int{1, 2, 3}
b := a[:2]
b = append(b, 9)
fmt.Println(a)
```

**B**

```go
a := [3]int{1, 2, 3}
b := a
b[0] = 9
fmt.Println(a[0], b[0])
```

**C**

```go
var ages map[string]int
fmt.Println(ages["ana"])
ages["ana"] = 31
```

## Exercises

There are four functions in [exercises.go](exercises.go). The test of the second one also checks that you left the original slice alone.

```bash
go test ./stages/03-collections
go test ./stages/03-collections -run Ex1   # only the first one
```

## Further reading

- [Go Slices: usage and internals](https://go.dev/blog/slices-intro), the best explanation of the diagram above
- [A Tour of Go: Slices](https://go.dev/tour/moretypes/7)
- [slices package](https://pkg.go.dev/slices)
- [Go maps in action](https://go.dev/blog/maps)
- [A Tour of Go: Maps](https://go.dev/tour/moretypes/19)
- [maps package](https://pkg.go.dev/maps)
