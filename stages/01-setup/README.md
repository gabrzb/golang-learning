# 1. Setup

By the end of this stage you can run, format and check a Go program, and read what the compiler tells you.

## Notes

1. [Hello World](01-hello-world.md): what every program has, and printing with `fmt`
2. [Toolchain](02-toolchain.md): installing Go, the commands you will use and how to read an error

## Exercises

The two functions in [exercises.go](exercises.go) are simple on purpose. They show how the exercises work in the other stages: each function returns a zero value until you solve it, so every test starts out failing.

```bash
go test ./stages/01-setup
go test ./stages/01-setup -run Ex1   # only the first one
```

## Further reading

- [A Tour of Go: Hello](https://go.dev/tour/basics/1)
- [fmt package](https://pkg.go.dev/fmt) lists every verb
- [Go by Example: Hello World](https://gobyexample.com/hello-world)
- [Download and install](https://go.dev/doc/install)
- [The go command](https://pkg.go.dev/cmd/go)
