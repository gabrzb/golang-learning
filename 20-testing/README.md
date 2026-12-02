# 20 Testing

```sh
go run ./20-testing
go test ./20-testing                             # tests, examples and fuzz seeds
go test -v -run TestReverse/multi-byte ./20-testing   # one subtest, verbose
go test -cover ./20-testing                      # coverage percentage
go test -bench=. -benchmem ./20-testing          # benchmarks
go test -fuzz=FuzzReverse -fuzztime=10s ./20-testing
```

- Test files end in `_test.go`. Test functions look like `func TestXxx(t *testing.T)`.
- `t.Errorf` reports a failure and keeps going. `t.Fatalf` stops the test.
- Table-driven tests keep cases in a slice and run each with `t.Run(name, ...)`. Adding a case costs one line.
- `func BenchmarkXxx(b *testing.B)` measures speed. Put the code under test inside `for b.Loop()`.
- `func ExampleXxx()` with an `// Output:` comment shows up in docs and fails if the output changes.
- `func FuzzXxx(f *testing.F)` feeds random inputs to find cases you did not think of.
- The `testing` package covers most needs. You do not need an assertion library.

## Links

- [testing package](https://pkg.go.dev/testing)
- [Go Wiki: Table-driven tests](https://go.dev/wiki/TableDrivenTests)
- [Tutorial: Getting started with fuzzing](https://go.dev/doc/tutorial/fuzz)
