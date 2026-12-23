# 11. Iterators

An iterator is a function that hands out one value at a time to the body of a `for`. It lets you go through data without building a slice first, or without end.

## Notes

1. [Iterators](01-iterators.md): `iter.Seq`, `yield` and stopping early

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/11-iterators/README.md).

**A**

```go
seq := func(yield func(int) bool) {
	fmt.Print("start ")
	yield(1)
}
fmt.Print("before ")
for n := range seq {
	fmt.Print(n)
}
```

**B**

```go
seq := func(yield func(int) bool) {
	yield(1)
	yield(2)
}
for n := range seq {
	fmt.Println(n)
	break
}
```

## Exercises

There are four functions in [exercises.go](exercises.go). The tests leave some loops early on purpose.

```bash
go test ./stages/11-iterators
go test ./stages/11-iterators -run Ex1   # only the first one
```

## Further reading

- [Range Over Function Types](https://go.dev/blog/range-functions)
- [iter package](https://pkg.go.dev/iter)
- [Go spec: For statements with range clause](https://go.dev/ref/spec#For_range)

After this stage, build the third project: the [mini `grep`](../../projects/03-mini-grep/README.md).
