# 8. Files and JSON

Files, network connections and strings in memory all look the same through `io.Reader` and `io.Writer`. Write a function for those interfaces and its tests won't need a file.

## Notes

1. [I/O and Files](01-io-files.md): `io.Reader`, `io.Writer`, `bufio` and files
2. [JSON](02-json.md): converting structs, tags and streams

## Predict first

Decide whether each snippet compiles and what it prints. Then check on your machine and in the [solutions](../../solutions/08-files-and-json/README.md).

**A**

```go
type User struct {
	Name string
	age  int
}
data, _ := json.Marshal(User{"Ana", 31})
fmt.Println(string(data))
```

**B**

```go
r := strings.NewReader("go")
first, _ := io.ReadAll(r)
second, _ := io.ReadAll(r)
fmt.Println(len(first), len(second))
```

## Exercises

There are four exercises in [exercises.go](exercises.go). The last one has two parts: the tags of the struct and the function that reads it.

```bash
go test ./stages/08-files-and-json
go test ./stages/08-files-and-json -run Ex1   # only the first one
```

## Further reading

- [io package](https://pkg.go.dev/io)
- [bufio package](https://pkg.go.dev/bufio)
- [Go by Example: Reading Files](https://gobyexample.com/reading-files)
- [JSON and Go](https://go.dev/blog/json)
- [encoding/json package](https://pkg.go.dev/encoding/json)
- [Go by Example: JSON](https://gobyexample.com/json)

After this stage, build the second project: the [task manager](../../projects/02-task-manager/README.md).
