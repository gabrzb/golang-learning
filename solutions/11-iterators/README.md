# Solutions: iterators

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `before start 1`. Creating the iterator runs nothing. Its body starts with the loop.

**B.** Prints `1` and panics. After the `break`, `yield` returns `false`, and calling it again is an error. Write `if !yield(1) { return }`.
