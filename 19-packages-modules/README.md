# 19 Packages and Modules

Every lesson so far fit in one file. Real projects split code into packages, and Go has two levels of organization for that: the package and the module.

## Packages

A package is a folder of `.go` files that all start with the same `package` line. This lesson has three:

```
19-packages-modules/
├── main.go                 package main
├── greet/
│   ├── greet.go            package greet
│   └── greet_test.go
└── internal/textutil/
    └── textutil.go         package textutil
```

`main` builds the program. The other two are libraries that `main` imports. By convention a package's name matches its folder name, and callers use that name as a prefix: `greet.Hello(...)`.

## Modules

A module is a tree of packages released together, defined by a `go.mod` file at its root. This whole repository is one module:

```
module github.com/gabrzb/golang-learning
```

That first line is the module path. To import a package, you write the module path followed by the folder:

```go
import "github.com/gabrzb/golang-learning/19-packages-modules/greet"
```

The path looks like a URL because, for public code, it is one: `go get` downloads modules from that location.

## Exported and unexported names

Go has no `public` or `private` keywords. The first letter decides. `Hello` and `DefaultGreeting` start with uppercase, so other packages can use them. `capitalize` starts with lowercase and stays inside `greet`:

```go
greet.Hello("gopher")    // works
greet.capitalize("x")    // compile error: not exported
```

Tests in the same package, like `greet_test.go`, can still reach `capitalize`, because they are part of `package greet`.

## internal

A package inside a folder named `internal` can be imported only by code rooted at the parent of that folder. `internal/textutil` is visible to everything under `19-packages-modules/` and invisible to the rest of the module and to other modules. Use it for helpers you do not want to support as public API.

## Dependencies

To use a third-party package, add it with `go get` and import it. Go records the version in `go.mod` and the checksums in `go.sum`, and every build uses exactly those versions:

```sh
go get github.com/google/uuid@latest   # add or upgrade a dependency
go mod tidy                            # add what is missing, remove what is unused
go list -m all                         # list every module in the build
```

This repository has one dependency, `golang.org/x/sync`, added in lesson 26. Open `go.mod` and `go.sum` to see how Go records it.

## Run it

```sh
go run ./19-packages-modules
go test ./19-packages-modules/...
```

`./...` means "this folder and everything below it". Try `go doc ./19-packages-modules/greet` to see the package documentation Go builds from your comments.

## Further reading

- [How to Write Go Code](https://go.dev/doc/code)
- [Tutorial: Create a Go module](https://go.dev/doc/tutorial/create-module)
- [Go Modules Reference](https://go.dev/ref/mod)
