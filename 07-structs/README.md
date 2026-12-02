# 07 Structs

A struct groups related values under one name. Go has no classes; structs plus methods (lesson 08) fill that role.

## Defining and creating structs

```go
type Address struct {
	City    string
	Country string
}
```

Create a value with a literal. Name the fields, so the code keeps working when someone adds a new field later:

```go
a := Address{City: "Porto", Country: "PT"}
```

Fields you leave out get their zero values. `var zero Person` gives you a struct with every field zeroed, ready to use.

The case of the first letter controls visibility. `City` is exported and visible to other packages; a field named `city` would stay inside this package. The same rule applies to types, functions and methods.

## Embedding

Go has no inheritance. Instead you embed one struct in another by writing its type without a field name:

```go
type Person struct {
	Name string
	Age  int
	Address
}
```

`Person` now has `City` and `Country` as if it declared them: `p.City` works, and `p.Address.City` still works too. Methods of `Address` get promoted the same way. Embedding expresses "has a" with the convenience of "is a", without a class hierarchy.

## Structs are values

Assigning a struct copies every field:

```go
q := p
q.Name = "Bia" // p.Name is unchanged
```

The same happens when you pass a struct to a function. If the function must change the caller's struct, pass a pointer; lesson 09 covers that.

Structs whose fields are all comparable support `==`, which compares field by field.

## Constructors

Go has no constructor keyword. When a struct needs setup, write a function named `NewX` that returns it:

```go
func NewPerson(name string, age int) Person {
	return Person{Name: name, Age: age}
}
```

When the zero value already works, skip the constructor. Many standard library types, like `sync.Mutex` and `bytes.Buffer`, work with no setup.

## Anonymous structs

For one-off data you can declare and use a struct type in the same expression:

```go
point := struct{ X, Y int }{1, 2}
```

You will see this in table-driven tests (lesson 20), where each test case is an anonymous struct.

## Run it

```sh
go run ./07-structs
```

`%+v` prints field names next to values; compare it with `%v` in the output.

## Further reading

- [A Tour of Go: Structs](https://go.dev/tour/moretypes/2)
- [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding)
- [Go by Example: Struct Embedding](https://gobyexample.com/struct-embedding)
