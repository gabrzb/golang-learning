# Solutions: packages and testing

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Doesn't compile: `println` starts with a lowercase letter, so it isn't exported by `fmt`.

**B.** Compiles and prints `double(3) = 6; want 5`. The code is right and the last case of the table is wrong. A message with the input, the result and the expected value shows it at once.
