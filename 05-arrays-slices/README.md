# 05 Arrays and Slices

You will use slices in nearly every Go program, and you will rarely use arrays directly. To use slices well, though, you need to know that every slice sits on top of an array.

## Arrays

An array has a fixed length, and that length is part of its type. `[3]int` and `[4]int` are different types, and you cannot pass one where the other is expected.

```go
var a [3]int          // [0 0 0]
b := [...]string{"x", "y"} // the compiler counts: [2]string
```

Arrays are values. Assigning one or passing it to a function copies every element, so changing the copy leaves the original alone. That makes arrays predictable but awkward for data that grows.

## Slices

A slice describes a section of an array with three fields: a pointer to the first element it can see, a length and a capacity.

```
s := []int{1, 2, 3, 4, 5}
t := s[1:3]

             ┌───┬───┬───┬───┬───┐
array        │ 1 │ 2 │ 3 │ 4 │ 5 │
             └───┴───┴───┴───┴───┘
               ▲   ▲
s: ptr ────────┘   │       len 5, cap 5
t: ptr ────────────┘       len 2, cap 4
```

`len` is how many elements the slice shows. `cap` is how many fit between the pointer and the end of the array. `s[low:high]` includes `low` and excludes `high`.

## append

`append` adds elements and returns a slice. When the array still has room, the new slice uses the same array. When it runs out, `append` allocates a bigger array, copies the elements and points the new slice there. You cannot know which happened, so you always write:

```go
s = append(s, 4, 5)
```

When you know the final size, `make([]int, 0, n)` creates an empty slice with capacity `n`, and the appends that follow never reallocate.

A `nil` slice has length 0 and works with `len`, `range` and `append`. You do not need to initialize a slice before appending to it.

## Shared memory

Because sub-slices point into the same array, writing through one changes what the other sees:

```go
base := []int{1, 2, 3, 4}
part := base[:2]
part[0] = 100
fmt.Println(base) // [100 2 3 4]
```

This sharing makes slicing cheap, and it also surprises people. When you need an independent copy, use `copy(dst, src)` or `slices.Clone(src)`.

## The slices package

The `slices` package covers the operations you would otherwise write by hand: `slices.Sort`, `slices.Contains`, `slices.Index`, `slices.Max`, `slices.Equal` and more. Check it before writing a loop.

## Run it

```sh
go run ./05-arrays-slices
```

Watch the `cap` values in the output after each `append`. Then change `make([]int, 0, 5)` to `make([]int, 0)` and see how the capacity grows.

## Further reading

- [Go Slices: usage and internals](https://go.dev/blog/slices-intro), the best explanation of the diagram above
- [A Tour of Go: Slices](https://go.dev/tour/moretypes/7)
- [slices package](https://pkg.go.dev/slices)
