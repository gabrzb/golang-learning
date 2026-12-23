# Maps

A map stores values by key and finds them in constant time on average. Go builds maps into the language, so you do not import anything to use them.

## Creating and using a map

The type `map[string]int` maps string keys to int values. You create one with a literal or with `make`:

```go
ages := map[string]int{
	"alice": 31,
	"bob":   25,
}
counts := make(map[string]int)
```

Reading, writing and deleting use the same bracket syntax:

```go
ages["carol"] = 40
fmt.Println(ages["alice"])
delete(ages, "bob")
```

Keys must be comparable with `==`. Strings, numbers, booleans, pointers and structs made of those work. Slices, maps and functions do not.

## Missing keys

Reading a key that is not in the map returns the zero value of the value type. `ages["dave"]` gives `0`, and you cannot tell whether Dave is missing or a newborn. The second return value settles it:

```go
age, ok := ages["dave"]
if !ok {
	fmt.Println("dave not found")
}
```

This "comma ok" form appears again with type assertions (the [Interfaces](../05-interfaces-and-generics/01-interfaces.md) note) and channel receives (the [Channels](../09-goroutines-and-channels/02-channels.md) note).

The zero value also makes counting short. `counts[w]++` works on a missing key because Go reads `0`, adds one and stores `1`. `wordCount` in [`main.go`](examples/02-maps/main.go) relies on that.

## Iteration order

`for k, v := range m` visits every entry, but Go randomizes the order on purpose, so code cannot depend on it. When you need a stable order, sort the keys first:

```go
for _, name := range slices.Sorted(maps.Keys(ages)) {
	fmt.Println(name, ages[name])
}
```

## nil maps

A map variable declared with `var m map[string]bool` is `nil`. Reading from it returns zero values, and writing to it panics. Create maps with `make` or a literal before you write to them.

Maps are also not safe for concurrent writes. The [Sync](../10-sync-and-context/01-sync.md) note shows how to protect one with a mutex.

## Run it

```sh
go run ./stages/03-collections/examples/02-maps
go test ./stages/03-collections/examples/02-maps
```

Add a plain `for name, age := range ages` loop to [`main.go`](examples/02-maps/main.go) and run it a few times. The order changes between runs.
