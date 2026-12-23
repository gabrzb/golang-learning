# Solutions: structs and pointers

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `0`. `Inc` has a value receiver, so it changes a copy. With `(c *Counter)`, it would print `1`.

**B.** Compiles and prints `Ana`. `u` is a copy of each item. To change the slice, write `users[i].Name`.

**C.** Compiles and prints `false true`. Comparing pointers compares addresses. Comparing structs compares their fields.
