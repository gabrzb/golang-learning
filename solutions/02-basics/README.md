# Solutions: basics

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `1`. The `:=` inside the block declares another `x`, which is gone when the block ends. With `x = 2`, it would print `3`.

**B.** Compiles and prints `2 1`. `len` of a string counts bytes, and `é` takes two in UTF-8. Converting to `[]rune` counts characters.

**C.** Doesn't compile: `declared and not used: count`. An unused variable is an error, not a warning.
