# 12. Concurrency patterns

Stages 9 and 10 gave you the parts. This one puts them together in the shapes that come up again and again in real programs.

## Notes

1. [Concurrency Patterns](01-concurrency-patterns.md): worker pool, fan-in, semaphore and `errgroup`

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/12-concurrency-patterns/README.md).

**A**

```go
slots := make(chan struct{}, 2)
slots <- struct{}{}
slots <- struct{}{}
select {
case slots <- struct{}{}:
	fmt.Println("in")
default:
	fmt.Println("full")
}
```

**B**

```go
results := make([]int, 3)
var wg sync.WaitGroup
for i := range results {
	wg.Go(func() { results[i] = i * i })
}
wg.Wait()
fmt.Println(results)
```

## Exercises

There are three exercises in [exercises.go](exercises.go).

```bash
go test ./stages/12-concurrency-patterns
go test ./stages/12-concurrency-patterns -run Ex1   # only the first one
```

## Further reading

- [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines)
- [errgroup package](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [Go by Example: Worker Pools](https://gobyexample.com/worker-pools)
