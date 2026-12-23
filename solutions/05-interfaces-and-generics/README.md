# Solutions: interfaces and generics

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Doesn't compile: `method Speak has pointer receiver`. Only `*Dog` implements `Speaker`, so it needs `&Dog{}`.

**B.** Compiles and prints `"" false`. The type assertion fails. With the second result, it gives the zero value and `false`; without it, it would panic.

**C.** Doesn't compile: `Age does not satisfy int | float64`. `Age` is another type, even though it is an `int` underneath. `~int` in the constraint accepts it.
