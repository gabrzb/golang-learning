# 21 I/O and Files

```sh
go run ./21-io-files
go test ./21-io-files
```

- `io.Reader` (`Read(p []byte)`) and `io.Writer` (`Write(p []byte)`) sit under files, network connections, buffers and HTTP bodies.
- Write functions that take `io.Reader` or `io.Writer`. Tests can then pass `strings.NewReader` instead of a real file.
- `os.ReadFile` and `os.WriteFile` handle small files in one call.
- `os.Open` reads, `os.Create` truncates or creates, `os.OpenFile` takes flags like `O_APPEND`.
- `bufio.Scanner` reads line by line. `bufio.Writer` batches writes; call `Flush` at the end.
- Check the error from `Close` on files you write. Use `filepath.Join` for paths.

## Links

- [io package](https://pkg.go.dev/io)
- [Go by Example: Reading Files](https://gobyexample.com/reading-files)
- [Go by Example: Writing Files](https://gobyexample.com/writing-files)
