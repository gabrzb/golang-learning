# 6. Errors

Go has no exceptions. A function that can fail returns an `error` as its last result, and the caller decides what to do. `panic` is for bugs in the program, not for a missing file.

## Notes

1. [Errors](01-errors.md): returning, wrapping and recognizing errors
2. [Defer, Panic and Recover](02-defer-panic-recover.md): cleaning up, and what happens on a panic

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/06-errors/README.md).

**A**

```go
for i := range 3 {
	defer fmt.Print(i, " ")
}
fmt.Print("end ")
```

**B**

```go
base := errors.New("no space")
err := fmt.Errorf("save: %v", base)
fmt.Println(err, errors.Is(err, base))
```

**C**

```go
type MyError struct{}

func (e *MyError) Error() string { return "failed" }

func run() error {
	var err *MyError
	return err
}

fmt.Println(run() == nil)
```

## Exercises

There are four exercises in [exercises.go](exercises.go). The third uses the type you finish in the second.

```bash
go test ./stages/06-errors
go test ./stages/06-errors -run Ex1   # only the first one
```

## Further reading

- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Errors are values](https://go.dev/blog/errors-are-values)
- [errors package](https://pkg.go.dev/errors)
- [Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [Effective Go: Defer](https://go.dev/doc/effective_go#defer)
- [Go by Example: Recover](https://gobyexample.com/recover)
