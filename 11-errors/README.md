# 11 Errors

Go has no exceptions. A function that can fail returns an `error` as its last result, and the caller decides what to do right there. The code gets a bit longer, and you always see where failures happen and how each one is handled.

## The error interface

`error` is an interface with one method:

```go
type error interface {
	Error() string
}
```

The simplest way to create one is `errors.New`. The calling pattern you will write thousands of times looks like this:

```go
name, err := findUser("9")
if err != nil {
	return err
}
```

## Sentinel errors

When callers need to react to a specific failure, the package exports an error value they can compare against:

```go
var ErrNotFound = errors.New("not found")
```

These are called sentinel errors. The standard library has many: `io.EOF`, `sql.ErrNoRows`, `os.ErrNotExist`.

## Wrapping

An error that says only "not found" is hard to debug. Each layer should add what it was doing. `fmt.Errorf` with the `%w` verb adds context and keeps the original error inside:

```go
return "", fmt.Errorf("find user %d: %w", id, ErrNotFound)
// message: "find user 9: not found"
```

The result is a chain: your message wraps `ErrNotFound`. Since the error is no longer equal to `ErrNotFound`, `err == ErrNotFound` fails. Use `errors.Is`, which walks the chain:

```go
if errors.Is(err, ErrNotFound) {
	// show a 404
}
```

## Custom error types

When callers need data about the failure, not only its kind, define a type with an `Error` method:

```go
type ValidationError struct {
	Field string
	Value string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %q", e.Field, e.Value)
}
```

`errors.As` searches the chain for an error of that type and fills your variable:

```go
var ve *ValidationError
if errors.As(err, &ve) {
	fmt.Println("bad field:", ve.Field)
}
```

The rule of thumb: `errors.Is` compares against a value, `errors.As` looks for a type.

`errors.Join` combines several errors into one, for example when you validate a form and want to report every problem at once. `Is` and `As` check each joined error.

## The typed nil trap

An interface value has two parts: a type and a value. It equals `nil` only when both parts are empty. Look at `checkAgeBuggy` in `main.go`:

```go
func checkAgeBuggy(age int) error {
	var ve *ValidationError // nil pointer
	if age < 0 {
		ve = &ValidationError{...}
	}
	return ve
}
```

For a valid age, `ve` is a nil pointer. Returning it as an `error` builds an interface whose type part is `*ValidationError` and whose value part is nil. That interface is not nil, so `checkAgeBuggy(30) != nil` is true, and the caller reports a failure that never happened.

```
error returned by checkAge(30)       error returned by checkAgeBuggy(30)
┌──────────┬──────────┐              ┌───────────────────┬──────────┐
│ type: -  │ value: - │  == nil      │ *ValidationError  │ value: - │  != nil
└──────────┴──────────┘              └───────────────────┴──────────┘
```

The fix: when there is no error, write `return nil`. Do not return a variable of a concrete error type, and declare error results as `error`, not `*MyError`. `checkAge` follows that rule.

## Habits worth building

Handle each error once: either log it or return it, not both, or the same failure shows up several times in your logs. Write messages in lowercase without trailing punctuation, since they get joined into longer messages. Reserve `panic` for bugs; lesson 12 explains why.

## Run it

```sh
go run ./11-errors
go test ./11-errors
```

The tests show how to assert on errors: they use `errors.Is` and `errors.As`, never string comparisons.

## Further reading

- [Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors)
- [Errors are values](https://go.dev/blog/errors-are-values)
- [errors package](https://pkg.go.dev/errors)
