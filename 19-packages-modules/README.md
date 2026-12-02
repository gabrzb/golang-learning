# 19 Packages and Modules

```sh
go run ./19-packages-modules
go test ./19-packages-modules/...
```

```
19-packages-modules/
├── main.go                 # package main, imports the two below
├── greet/                  # package greet
│   ├── greet.go
│   └── greet_test.go
└── internal/textutil/      # importable only from inside 19-packages-modules
```

- A package is a folder of `.go` files that share a `package` line. A module is a tree of packages with one `go.mod` at the root.
- This repo is one module: `github.com/gabrzb/golang-learning`. Import a package with the module path plus its folder.
- Uppercase names (`Hello`) are exported. Lowercase names (`capitalize`) stay private to the package.
- A folder named `internal` hides its packages from code outside the parent folder.
- `./...` matches the current folder and every folder below it.

Useful module commands:

```sh
go mod init github.com/you/project   # create go.mod
go get github.com/google/uuid@latest   # add or upgrade a dependency
go mod tidy                          # add missing and remove unused dependencies
go list -m all                       # list every module in the build
```

## Links

- [How to Write Go Code](https://go.dev/doc/code)
- [Tutorial: Create a Go module](https://go.dev/doc/tutorial/create-module)
- [Go Modules Reference](https://go.dev/ref/mod)
