# Learning Go

A path of 14 stages and 4 projects for people who already program in another language. [Learning Rust](https://github.com/gabrzb/rust-learning) follows the same method, with the same projects.

## Contents

- [About Go](#about-go)
- [How to study](#how-to-study)
- [How to run](#how-to-run)
- [Folders](#folders)
- [Path](#path)
- [More](#more)
- [License](#license)

## About Go

Robert Griesemer, Rob Pike and Ken Thompson started Go at Google in 2007. They wanted a language for large codebases and large teams: fast to compile, easy to read, and built for machines with many cores. Google released it as open source in 2009, and Go 1.0 came out in 2012.

A few choices define the language:

- **Small on purpose.** The spec has 25 keywords. There are no classes, no inheritance and no exceptions; you get structs, interfaces and errors as values. You can learn the whole language in a few weeks and read anyone's code afterwards.
- **Compiled and statically typed.** `go build` produces a single binary with no runtime to install. Compilation takes seconds, even for big projects. A garbage collector manages memory.
- **Concurrency in the language.** Goroutines and channels (stages 9, 10 and 12) make concurrent code look like ordinary code.
- **Tools included.** `go fmt` settles code style, `go test` runs tests and benchmarks, `go vet` finds bugs, and `go mod` manages dependencies. Every Go project uses the same ones.
- **Stable.** The Go 1 compatibility promise means code written for Go 1.0 still compiles today.

You find Go in cloud infrastructure (Docker, Kubernetes and Terraform are written in it), in web services and APIs, and in command-line tools.

## How to study

Go through the stages in order. In each one:

1. Read the stage notes and run the examples. Change something and see what happens.
2. Answer "Predict first" before running the snippets.
3. Solve the exercises in `exercises.go`, replacing each `TODO` with your solution.
4. Run the stage tests. Open `solutions/` only after you've tried.

After stages 4, 8, 11 and 14, build the project that brings them together.

## How to run

You need the Go version listed in `go.mod`. To install it, see [stage 1](stages/01-setup/02-toolchain.md).

```bash
go run ./stages/04-structs-and-pointers/examples/01-structs   # run one example
go test ./stages/04-structs-and-pointers                      # test your exercises
go test ./stages/04-structs-and-pointers -run Ex1             # only the first one
```

The tests of the exercises and projects fail until you solve them, so `go test ./...` starts out red.

With [Task](https://taskfile.dev):

```bash
task example -- 04-structs-and-pointers/examples/01-structs
task test -- 04-structs-and-pointers
task solutions               # test the solutions, without touching your answers
task check                   # fmt + lint + solutions, before you commit
```

`task --list` shows every task. CI ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) runs `task ci` on each push to `main` and each pull request. It tests the solutions, not the blank exercises.

## Folders

- `stages/`: the notes, examples and exercises of each stage.
- `projects/`: the four projects, with requirements, tests and a starting point for you to complete.
- `solutions/`: the answers to both. Those of the projects are in `solutions/projects/`.

## Path

### Foundations

- [ ] 1. [Setup](stages/01-setup/README.md): first program, `fmt`, commands, reading errors
- [ ] 2. [Basics](stages/02-basics/README.md): variables, types, control flow, functions, closures
- [ ] 3. [Collections](stages/03-collections/README.md): arrays, slices, maps
- [ ] 4. [Structs and pointers](stages/04-structs-and-pointers/README.md): embedding, methods, receivers, `nil`
- [ ] **Project:** [guessing game](projects/01-guessing-game/README.md)

### Building programs

- [ ] 5. [Interfaces and generics](stages/05-interfaces-and-generics/README.md): implicit interfaces, type switches, type parameters
- [ ] 6. [Errors](stages/06-errors/README.md): wrapping, `errors.Is`, `defer`, `panic`, `recover`
- [ ] 7. [Packages and testing](stages/07-packages-and-testing/README.md): modules, `internal`, table-driven tests, fuzzing
- [ ] 8. [Files and JSON](stages/08-files-and-json/README.md): `io.Reader`, `bufio`, struct tags, streaming
- [ ] **Project:** [task manager](projects/02-task-manager/README.md)

### Concurrency and iterators

- [ ] 9. [Goroutines and channels](stages/09-goroutines-and-channels/README.md): `sync.WaitGroup`, pipelines, `select`
- [ ] 10. [Sync and context](stages/10-sync-and-context/README.md): `Mutex`, `Once`, atomics, cancellation, timeouts
- [ ] 11. [Iterators](stages/11-iterators/README.md): `iter.Seq`, range over functions, `yield`
- [ ] **Project:** [mini `grep`](projects/03-mini-grep/README.md)

### Beyond the basics

- [ ] 12. [Concurrency patterns](stages/12-concurrency-patterns/README.md): worker pool, fan-in, semaphore, `errgroup`
- [ ] 13. [HTTP](stages/13-http/README.md): routing, middleware, clients, timeouts
- [ ] 14. [Logging and time](stages/14-logging-and-time/README.md): `slog`, durations, layouts, time zones
- [ ] **Final project:** [HTTP server](projects/04-http-server/README.md)

## More

- [A Tour of Go](https://go.dev/tour)
- [Go by Example](https://gobyexample.com)
- [Effective Go](https://go.dev/doc/effective_go)

## License

[MIT](LICENSE)
