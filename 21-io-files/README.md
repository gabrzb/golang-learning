# 21 I/O and Files

Reading a file, reading an HTTP response and reading from a network socket look the same in Go. They all go through two small interfaces in the `io` package. Learn those two and most I/O code follows.

## Reader and Writer

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}
```

A `Reader` fills the byte slice you give it and reports how many bytes it wrote there. At the end of the data it returns `io.EOF`. A `Writer` takes bytes and stores or sends them somewhere. `*os.File`, `net.Conn`, `http.Request.Body`, `bytes.Buffer` and `strings.Reader` all satisfy one or both.

That is why `countLines` takes an `io.Reader` instead of a file name:

```go
func countLines(r io.Reader) (int, error)
```

`main` passes it an open file. The test passes `strings.NewReader("one\ntwo")` and needs no file on disk. Accepting the interface makes the function easier to test and to reuse.

## Whole files at once

For small files, `os.ReadFile` and `os.WriteFile` do everything in one call:

```go
os.WriteFile(path, []byte("first line\n"), 0o644)
data, err := os.ReadFile(path)
```

`0o644` is the Unix permission for a new file: the owner can read and write, everyone else can read. Windows mostly ignores it.

## Opening files

`os.Open` opens for reading. `os.Create` creates or truncates for writing. `os.OpenFile` takes flags when you need something else, such as appending:

```go
f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
```

Close every file you open. For files you read, `defer f.Close()` is enough. For files you write, check the error `Close` returns, because the operating system may report a failed write only at that point. `appendLines` returns `f.Close()` for that reason.

## Buffering

Each `Write` on a file can be a system call, which is slow when you write many small pieces. `bufio.NewWriter` collects writes in memory and sends them in large chunks. Call `Flush` at the end, or the last chunk never reaches the file.

On the reading side, `bufio.Scanner` splits input into lines:

```go
scanner := bufio.NewScanner(r)
for scanner.Scan() {
	line := scanner.Text()
}
if err := scanner.Err(); err != nil { ... }
```

It holds one line in memory at a time, so it handles files larger than your RAM. Check `scanner.Err()` after the loop; `Scan` returns false both at the end and on an error.

## Streaming

`io.Copy(dst, src)` moves everything from a Reader to a Writer in chunks. `main.go` copies the file to `os.Stdout`. The same call copies an HTTP body to a file or one socket to another, without loading the whole thing into memory.

## Paths

Build paths with `filepath.Join(dir, "notes.txt")`. It uses `\` on Windows and `/` elsewhere. `os.MkdirTemp` creates a temporary folder, and in tests `t.TempDir()` gives you one that Go deletes when the test ends.

## Run it

```sh
go run ./21-io-files
go test ./21-io-files
```

Comment out the `w.Flush()` line in `appendLines` and run it. The second and third lines never reach the file.

## Further reading

- [io package](https://pkg.go.dev/io)
- [bufio package](https://pkg.go.dev/bufio)
- [Go by Example: Reading Files](https://gobyexample.com/reading-files)
