# golang-learning

Short Go lessons, one concept per folder. Each folder has a `README.md` that explains the concept, a `main.go` you read next to it and run, and tests where they teach something.

## Contents

- [About Go](#about-go)
- [How to run](#how-to-run)
- [Lessons](#lessons)
  - [Language basics](#language-basics) (01 to 09)
  - [Types and errors](#types-and-errors) (10 to 13)
  - [Concurrency](#concurrency) (14 to 18)
  - [Packages and testing](#packages-and-testing) (19 and 20)
  - [Standard library](#standard-library) (21 to 24)
  - [Beyond the basics](#beyond-the-basics) (25 to 28)
- [More](#more)
- [License](#license)

## About Go

Robert Griesemer, Rob Pike and Ken Thompson started Go at Google in 2007. They wanted a language for large codebases and large teams: fast to compile, easy to read, and built for machines with many cores. Google released it as open source in 2009, and Go 1.0 came out in 2012.

A few choices define the language:

- **Small on purpose.** The spec has 25 keywords. There are no classes, no inheritance and no exceptions; you get structs, interfaces and errors as values. You can learn the whole language in a few weeks and read anyone's code afterwards.
- **Compiled and statically typed.** `go build` produces a single binary with no runtime to install. Compilation takes seconds, even for big projects. A garbage collector manages memory.
- **Concurrency in the language.** Goroutines and channels (lessons 14 to 18) make concurrent code look like ordinary code.
- **Tools included.** `go fmt` settles code style, `go test` runs tests and benchmarks, `go vet` finds bugs, and `go mod` manages dependencies. Every Go project uses the same ones.
- **Stable.** The Go 1 compatibility promise means code written for Go 1.0 still compiles today.

You find Go in cloud infrastructure (Docker, Kubernetes and Terraform are written in it), in web services and APIs, and in command-line tools.

Read the lessons in order. Each one builds on the ones before it, and the READMEs point back when they do.

## How to run

You need the Go version listed in `go.mod`.

```sh
go run ./01-hello-world      # run one lesson
go test ./...                # run every test
go test -v ./20-testing      # run one lesson's tests
```

With [Task](https://taskfile.dev):

```sh
task run -- 01-hello-world
task test
task check                   # fmt + vet + test, before you commit
task ci                      # what CI runs: gofmt check, vet, tests with -race
```

`task --list` shows every task. CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) installs Go and Task, then runs `task ci` on each push to `main` and each pull request. To change what CI checks, edit the `ci` task in `Taskfile.yml`. The `-race` flag needs a C compiler, so on Windows `task ci` may fail locally while it passes in CI.

## Lessons

### Language basics

| #  | Lesson | Topics |
|----|--------|--------|
| 01 | [hello-world](01-hello-world) | `package main`, `fmt` |
| 02 | [variables-types](02-variables-types) | `var`, `:=`, zero values, constants, `iota`, strings and runes |
| 03 | [control-flow](03-control-flow) | `if`, `switch`, `for`, labels |
| 04 | [functions](04-functions) | multiple returns, variadic, function values, closures |
| 05 | [arrays-slices](05-arrays-slices) | arrays, slices, `append`, `copy`, `slices` package |
| 06 | [maps](06-maps) | create, lookup, delete, iteration order |
| 07 | [structs](07-structs) | struct types, embedding, anonymous structs |
| 08 | [methods](08-methods) | value and pointer receivers |
| 09 | [pointers](09-pointers) | `&`, `*`, `new`, nil |

### Types and errors

| #  | Lesson | Topics |
|----|--------|--------|
| 10 | [interfaces](10-interfaces) | implicit interfaces, type assertions, type switches |
| 11 | [errors](11-errors) | wrapping, `errors.Is`, `errors.As`, custom errors |
| 12 | [defer-panic-recover](12-defer-panic-recover) | `defer`, `panic`, `recover` |
| 13 | [generics](13-generics) | type parameters, constraints, generic types |

### Concurrency

| #  | Lesson | Topics |
|----|--------|--------|
| 14 | [goroutines](14-goroutines) | `go`, `sync.WaitGroup` |
| 15 | [channels](15-channels) | buffered, unbuffered, close, pipelines |
| 16 | [select](16-select) | multiplexing, timeouts, non-blocking ops |
| 17 | [sync](17-sync) | `Mutex`, `RWMutex`, `Once`, atomics |
| 18 | [context](18-context) | cancellation, timeouts, values |

### Packages and testing

| #  | Lesson | Topics |
|----|--------|--------|
| 19 | [packages-modules](19-packages-modules) | exported names, `internal`, `go.mod` |
| 20 | [testing](20-testing) | table-driven tests, benchmarks, examples, fuzzing |

### Standard library

| #  | Lesson | Topics |
|----|--------|--------|
| 21 | [io-files](21-io-files) | `io.Reader`, `bufio`, files |
| 22 | [json](22-json) | marshal, unmarshal, struct tags, streaming |
| 23 | [http-server](23-http-server) | `ServeMux` routing, handlers, middleware |
| 24 | [http-client](24-http-client) | requests, timeouts, decoding responses |

### Beyond the basics

| #  | Lesson | Topics |
|----|--------|--------|
| 25 | [iterators](25-iterators) | `iter.Seq`, range over functions, `yield` |
| 26 | [concurrency-patterns](26-concurrency-patterns) | worker pool, fan-in, semaphore, `errgroup` |
| 27 | [logging-slog](27-logging-slog) | structured logs, levels, handlers |
| 28 | [time](28-time) | durations, layouts, time zones |

## More

- [A Tour of Go](https://go.dev/tour)
- [Go by Example](https://gobyexample.com)
- [Effective Go](https://go.dev/doc/effective_go)

## License

[MIT](LICENSE)
