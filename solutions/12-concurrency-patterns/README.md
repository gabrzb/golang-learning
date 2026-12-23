# Solutions: concurrency patterns

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `full`. A channel with a buffer of 2 works as a semaphore: the third one has to wait until someone receives.

**B.** Compiles and prints `[0 1 4]`. The order in which the goroutines run changes, but each one writes to its own slot. There is no race and the result is always the same.
