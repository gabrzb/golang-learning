# Solutions: collections

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `[1 2 9]`. `b` has length 2 but capacity 3, so `append` writes in the free slot, which is the third item of `a`.

**B.** Compiles and prints `1 9`. `a` is an array, not a slice. Assigning an array copies every item.

**C.** Compiles, prints `0` and then panics with `assignment to entry in nil map`. Reading from a nil map is fine; writing isn't.
