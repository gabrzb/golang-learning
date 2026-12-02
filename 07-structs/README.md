# 07 Structs

```sh
go run ./07-structs
```

- A struct groups named fields: `type Person struct { Name string }`.
- Fields starting with an uppercase letter are exported (visible to other packages).
- Embedding a struct promotes its fields and methods to the outer struct. Go uses this instead of inheritance.
- Assigning a struct copies it. Pass a pointer when a function must change the original (see lesson 09).
- `NewPerson(...)` functions replace constructors.

## Links

- [A Tour of Go: Structs](https://go.dev/tour/moretypes/2)
- [Go by Example: Structs](https://gobyexample.com/structs)
- [Go by Example: Struct Embedding](https://gobyexample.com/struct-embedding)
