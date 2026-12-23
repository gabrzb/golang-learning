# Solutions: files and JSON

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `{"Name":"Ana"}`. `age` starts with a lowercase letter, so the `json` package can't see it. It is left out without an error.

**B.** Compiles and prints `2 0`. A reader moves forward as it is read. The second call starts at the end.
