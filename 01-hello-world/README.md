# 01 Hello World

A Go program starts in `func main()` inside `package main`. The `fmt` package prints to standard output.

```sh
go run ./01-hello-world
```

- `Println` prints its arguments with spaces between them and a newline at the end.
- `Printf` takes a format string with verbs: `%s` string, `%d` integer, `%v` any value.
- `Sprintf` returns the formatted string instead of printing it.

## Links

- [A Tour of Go: Hello](https://go.dev/tour/basics/1)
- [fmt package](https://pkg.go.dev/fmt)
- [Go by Example: Hello World](https://gobyexample.com/hello-world)
