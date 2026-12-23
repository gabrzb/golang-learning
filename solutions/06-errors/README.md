# Solutions: errors

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `end 2 1 0`. Deferred calls run when the function returns, in reverse order. The arguments are evaluated at the `defer` line, so each one keeps its own `i`.

**B.** Compiles and prints `save: no space false`. `%v` copies only the text. With `%w`, the new error wraps the original and `errors.Is` finds it.

**C.** Compiles and prints `false`. The interface holds a type, `*MyError`, and a nil pointer. It is only nil when both parts are empty. Write `return nil`.
