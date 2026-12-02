# 25 Iterators

`for range` works on slices, maps, strings, channels and integers. Since Go 1.23 it also works on functions, which lets your own types offer a loop as natural as ranging over a slice. You already used one in lesson 06: `maps.Keys(m)` returns an iterator.

## The shape of an iterator

An iterator is a function that takes a `yield` function and calls it once per value:

```go
func Countdown(from int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := from; i >= 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}
```

`iter.Seq[int]` is a name for the type `func(yield func(int) bool)`. When you write

```go
for n := range Countdown(3) {
	fmt.Print(n, " ")
}
```

Go turns the loop body into the `yield` function and calls `Countdown(3)` with it. Each `yield(i)` runs the body once with `n = i`. The iterator controls the loop; the body decides what to do with each value.

## Stopping early

`yield` returns a `bool`. It returns `false` when the loop body ran `break` or `return`, which tells the iterator to stop. Every iterator must check it:

```go
if !yield(i) {
	return
}
```

If an iterator ignores `false` and calls `yield` again, the program panics with `range function continued iteration after function for loop body returned false`. `TestBreakStopsIterator` checks that `Countdown` stops cleanly.

Because the caller can stop at any time, an iterator can be infinite. `Fibonacci` loops forever, and the loop in `main` breaks once the numbers pass 50.

## Two values per step

`iter.Seq2[K, V]` yields two values at a time, the way ranging over a slice gives index and value. `Playlist.All` uses it to yield each song with its position:

```go
for pos, song := range p.All() {
	fmt.Println(pos, song)
}
```

The slice stays private. Callers can loop over the songs but cannot append to the slice or reorder it. The convention is to name such a method `All`, as the standard library does.

## Composing iterators

An iterator can wrap another one. `Filter` ranges over its input and yields only the values that pass a test; `Take` stops after `n` values:

```go
evens := slices.Collect(Take(Filter(Fibonacci(), isEven), 5))
// [0 2 8 34 144]
```

Nothing runs when you build this chain. The work starts when `slices.Collect` ranges over it, and each value flows through the whole chain before the next one gets computed. That is why this line finishes even though `Fibonacci` never ends: `Take` stops pulling after five values.

## In the standard library

`slices.All`, `slices.Values` and `slices.Backward` produce iterators over a slice. `maps.Keys`, `maps.Values` and `maps.All` do the same for maps. `slices.Collect`, `slices.Sorted` and `maps.Collect` consume an iterator and build a slice or map. Combined, they replace many hand-written loops:

```go
for _, name := range slices.Sorted(maps.Keys(ages)) { ... }
```

## When to write one

Write an iterator when your type holds a collection you want callers to loop over without exposing its internals, or when values are computed on demand and you do not want to build a whole slice first. When you already have a slice, return the slice.

## Run it

```sh
go run ./25-iterators
go test ./25-iterators
```

Delete the `if !yield(i)` check in `Countdown`, call `yield(i)` alone, and run the tests to see the panic.

## Further reading

- [Range Over Function Types](https://go.dev/blog/range-functions)
- [iter package](https://pkg.go.dev/iter)
- [Go spec: For statements with range clause](https://go.dev/ref/spec#For_range)
