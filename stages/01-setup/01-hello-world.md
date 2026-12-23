# Hello World

Before you learn any syntax, you need to know how Go finds the starting point of a program. Open [`main.go`](examples/01-hello-world/main.go) and you will see two things that every runnable Go program has.

The first line, `package main`, tells the compiler this folder builds an executable. Other package names build libraries that you import from somewhere else (the [Packages and Modules](../07-packages-and-testing/01-packages-modules.md) note). Inside that package, the compiler looks for `func main()`. Execution starts there, and when `main` returns, the program ends.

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
go run ./stages/01-setup/examples/01-hello-world
```

`go run` compiles to a temporary binary and runs it. `go build ./stages/01-setup/examples/01-hello-world` produces a binary you can keep.

Next: [Toolchain](02-toolchain.md)
