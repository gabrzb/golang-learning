# Solutions: goroutines and channels

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles, but never prints. Without a buffer, the send waits for a receiver, and the only goroutine is the one sending. The program ends with `all goroutines are asleep - deadlock!`.

**B.** Compiles and prints `7 0`. A closed channel delivers what is still in the buffer, and after that the zero value, without waiting. `v, ok := <-ch` tells the two apart.

**C.** Compiles and prints `nothing yet`. With a `default`, `select` doesn't wait.
