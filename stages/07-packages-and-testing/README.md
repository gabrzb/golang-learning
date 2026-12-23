# 7. Packages and testing

A folder is a package, and a capital letter makes a name public. The test runner comes with Go and needs nothing but functions with the right names.

## Notes

1. [Packages and Modules](01-packages-modules.md): organizing code, `internal` and dependencies
2. [Testing](02-testing.md): tables of cases, benchmarks, examples and fuzzing

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/07-packages-and-testing/README.md).

**A**

```go
fmt.println("hi")
```

**B**

```go
cases := []struct{ a, want int }{{1, 2}, {2, 4}, {3, 5}}
for _, c := range cases {
	if got := c.a * 2; got != c.want {
		fmt.Printf("double(%d) = %d; want %d\n", c.a, got, c.want)
	}
}
```

## Exercises

There are three exercises in [exercises.go](exercises.go). In the last one the roles are swapped: you write the test, and it has to find the bugs.

```bash
go test ./stages/07-packages-and-testing
go test ./stages/07-packages-and-testing -run Ex1   # only the first one
```

## Further reading

- [How to Write Go Code](https://go.dev/doc/code)
- [Tutorial: Create a Go module](https://go.dev/doc/tutorial/create-module)
- [Go Modules Reference](https://go.dev/ref/mod)
- [testing package](https://pkg.go.dev/testing)
- [Go Wiki: Table-driven tests](https://go.dev/wiki/TableDrivenTests)
- [Tutorial: Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz)
