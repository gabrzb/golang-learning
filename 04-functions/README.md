# 04 Functions

Functions in Go look familiar, but three features change how you write programs: multiple return values, functions as values, and closures. Together they replace exceptions, callback interfaces and small classes you might use in other languages.

## Multiple return values

A function can return more than one value. Go uses this for errors: the function returns its result and an error, and the caller checks the error right away.

```go
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

q, err := divide(10, 0)
if err != nil {
	// handle it
}
```

When you do not need one of the results, assign it to `_`. The compiler rejects unused variables, so `_` is how you say "I am ignoring this on purpose".

You can also name the results. Named results start as zero values, and a bare `return` sends back their current values. `split` in `main.go` uses this. Keep it for short functions; in long ones a bare `return` hides what you return.

## Variadic functions

A `...` before the last parameter's type accepts any number of arguments. Inside the function the parameter is a slice:

```go
func sum(nums ...int) int { ... }

sum(1, 2, 3)
sum(nums...) // spread an existing slice
```

`fmt.Println` is variadic, which is why it accepts as many values as you pass.

## Functions as values

A function has a type, like `func(int) int`, and you can store it in a variable or pass it as an argument. `apply` takes a slice and a function and runs the function on each element:

```go
doubled := apply(nums, func(n int) int { return n * 2 })
```

The function you pass can be an anonymous literal, like above, or an existing one, like `strings.ToUpper`.

## Closures

A function literal can use variables from the function that created it. It keeps those variables alive even after the outer function returns:

```go
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

next := counter()
next() // 1
next() // 2
```

Each call to `counter` creates a new `count`, so two counters never share state. Closures show up in goroutines (lesson 14), HTTP handlers (lesson 23) and anywhere you need a small piece of state without a struct.

## Run it

```sh
go run ./04-functions
go test ./04-functions
```

`main_test.go` checks each function. Read it as a preview of lesson 20.

## Further reading

- [A Tour of Go: Functions](https://go.dev/tour/basics/4) and [function closures](https://go.dev/tour/moretypes/25)
- [Go by Example: Multiple Return Values](https://gobyexample.com/multiple-return-values)
- [Go by Example: Closures](https://gobyexample.com/closures)
