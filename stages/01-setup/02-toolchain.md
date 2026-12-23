# Toolchain

One program, `go`, does everything: it builds, tests, formats and downloads dependencies. Install it from [go.dev/dl](https://go.dev/dl/) and check the version, which must be at least the one in `go.mod`:

```sh
go version
```

## The commands you will use

| Command | What it does |
|---------|--------------|
| `go run ./folder` | compiles to a temporary binary and runs it |
| `go build ./folder` | compiles and keeps the binary |
| `go test ./folder` | runs the tests |
| `go fmt ./...` | formats the code. There is one style, and nobody argues about it |
| `go vet ./...` | points out code that compiles but is probably wrong |
| `go doc fmt.Println` | shows the documentation in the terminal |

`./...` means "this folder and everything below it".

## Reading an error

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	var year int = "2009"
	fmt.Println(yaer)
}
```

```text
./main.go:5:2: "os" imported and not used
./main.go:9:6: declared and not used: year
./main.go:9:17: cannot use "2009" (untyped string constant) as int value in variable declaration
./main.go:10:14: undefined: yaer
```

Each line has the file, the line, the column and the problem. Start with the first one, since later errors are sometimes a consequence of it. Note that an unused import or variable is an error: Go refuses to compile it.

## Practice

Create a project **outside this repository**, paste the program above into `main.go` and fix it using only the messages:

```sh
mkdir playground
cd playground
go mod init playground
go run .
```

Then break the indentation, run `go fmt` and see what changed.
