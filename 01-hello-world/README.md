# 01 Hello World

Before you learn any syntax, you need to know how Go finds the starting point of a program. Open `main.go` and you will see two things that every runnable Go program has.

The first line, `package main`, tells the compiler this folder builds an executable. Other package names build libraries that you import from somewhere else (lesson 19). Inside that package, the compiler looks for `func main()`. Execution starts there, and when `main` returns, the program ends.

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
}
```

## Printing with fmt

Go keeps printing in the `fmt` package, so you import it. Its three most common functions differ in small ways:

`Println` takes any number of values, puts a space between them and adds a newline. You use it for quick output.

`Printf` takes a format string and fills in the blanks, called verbs. `%s` takes a string, `%d` an integer and `%v` any value in its default format. It adds no newline, so you write `\n` yourself.

```go
fmt.Printf("Hello, %s! Your name has %d letters.\n", name, len(name))
```

`Sprintf` formats the same way but returns the string instead of printing it. Reach for it when you need the text for something else, like a log message or an error.

When you are unsure what a value holds, `fmt.Printf("%v\n", x)` and `fmt.Printf("%T\n", x)` (its type) answer most questions.

## Run it

```sh
go run ./01-hello-world
```

`go run` compiles to a temporary binary and runs it. `go build ./01-hello-world` produces a binary you can keep.

## Further reading

- [A Tour of Go: Hello](https://go.dev/tour/basics/1)
- [fmt package](https://pkg.go.dev/fmt) lists every verb
- [Go by Example: Hello World](https://gobyexample.com/hello-world)
