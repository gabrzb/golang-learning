# Solutions: sync and context

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `still here context canceled`. Cancelling doesn't interrupt anything. It closes `ctx.Done()`, and the code has to look.

**B.** Compiles and prints `run 0`. Only the first call runs, even if the later ones receive another function.
