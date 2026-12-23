# Testing

Go ships with a test runner and a `testing` package, and most Go projects use nothing else. You have seen `main_test.go` files in earlier examples; this note explains the pieces. Read [`strings_test.go`](examples/02-testing/strings_test.go) next to this note.

## Test files and functions

Tests live in files ending in `_test.go`, next to the code they test. `go build` ignores them and `go test` compiles them. A test is a function whose name starts with `Test` and that takes a `*testing.T`:

```go
func TestReverse(t *testing.T) {
	if got := Reverse("abc"); got != "cba" {
		t.Errorf("Reverse(%q) = %q; want %q", "abc", got, "cba")
	}
}
```

`t.Errorf` marks the test as failed and keeps going, so one run reports every broken case. `t.Fatalf` stops the test at once; use it when the remaining checks make no sense, for example after a failed setup step.

Go has no assertion helpers built in. You write a plain `if` and a message that shows the input, what you got and what you wanted. Messages in the form `Func(input) = got; want want` let you understand a failure without opening the test.

## Table-driven tests

When you test the same function with many inputs, put the inputs in a slice and loop:

```go
tests := []struct {
	name string
	in   string
	want string
}{
	{"empty", "", ""},
	{"ascii", "hello", "olleh"},
	{"multi-byte", "Hello, 世界", "界世 ,olleH"},
}
for _, tt := range tests {
	t.Run(tt.name, func(t *testing.T) {
		if got := Reverse(tt.in); got != tt.want {
			t.Errorf(...)
		}
	})
}
```

A new case costs one line. `t.Run` makes each case a named subtest, so failures say which case broke, and you can run a single case with `-run TestReverse/multi-byte`.

## Benchmarks

A benchmark measures how long code takes. The framework decides how many iterations to run; you put the code inside `for b.Loop()`:

```go
func BenchmarkReverse(b *testing.B) {
	s := strings.Repeat("gopher", 100)
	for b.Loop() {
		Reverse(s)
	}
}
```

Setup before the loop does not count toward the time. `-benchmem` adds allocations per operation.

## Examples

An `Example` function is documentation that also runs as a test. `go test` compares what it prints with the `// Output:` comment, and `go doc` shows it next to the function:

```go
func ExampleReverse() {
	fmt.Println(Reverse("stressed"))
	// Output: desserts
}
```

## Fuzzing

You picked the inputs in the table yourself, so the table only covers cases you thought of. A fuzz test describes a property that should hold for every input, and Go generates inputs to try to break it. For `Reverse`, reversing twice must give back the original:

```go
f.Fuzz(func(t *testing.T, s string) {
	if Reverse(Reverse(s)) != s { ... }
})
```

A plain `go test` runs only the seeds added with `f.Add`. With `-fuzz` it keeps generating inputs until it finds a failure or the time runs out. Failing inputs get saved under `testdata/fuzz/` and become permanent test cases.

## Run it

```sh
go test ./stages/07-packages-and-testing/examples/02-testing                                  # tests, examples, fuzz seeds
go test -v -run TestReverse/multi-byte ./stages/07-packages-and-testing/examples/02-testing   # one subtest, verbose
go test -cover ./stages/07-packages-and-testing/examples/02-testing                           # coverage percentage
go test -bench=. -benchmem ./stages/07-packages-and-testing/examples/02-testing               # benchmarks
go test -fuzz=FuzzReverse -fuzztime=10s ./stages/07-packages-and-testing/examples/02-testing  # fuzzing
```

Remove the `utf8.ValidString` check from `FuzzReverse` and fuzz again. Go finds an input that breaks `Reverse` within seconds: invalid UTF-8 bytes do not survive the conversion to runes.
