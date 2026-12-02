# 11 Errors

```sh
go run ./11-errors
go test ./11-errors
```

- An error is a value of the `error` interface: `Error() string`. Return it as the last result and check it right away.
- `errors.New("msg")` creates a simple error. Package-level ones (`ErrNotFound`) are called sentinel errors.
- `fmt.Errorf("context: %w", err)` wraps an error and adds context.
- `errors.Is(err, ErrNotFound)` compares against a value anywhere in the wrap chain.
- `errors.As(err, &target)` finds an error of a given type in the chain.
- `errors.Join` merges several errors into one.
- Wrap errors at each layer with what that layer was doing. Avoid logging and returning the same error.

## Links

- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Go by Example: Errors](https://gobyexample.com/errors)
- [errors package](https://pkg.go.dev/errors)
