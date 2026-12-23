# Solutions: HTTP

The code exercises are solved in [exercises.go](exercises.go).

## Predict first

**A.** Compiles and prints `404`. Only the first status counts. That is why a handler needs a `return` after answering with an error.

**B.** Compiles and prints `<nil>`. The client only returns an error when there is no response. A 404 is a response, so check `StatusCode`. This snippet also forgets to close the body.
