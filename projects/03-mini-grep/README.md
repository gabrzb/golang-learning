# Project: mini grep

A program that searches for text in a file and shows the lines where it appears, like the `grep` in your terminal. It uses an iterator to deliver each line as soon as it is found.

```text
$ minigrep -n rust notes.txt
3:learning rust
8:rust has no null
$ minigrep -i RUST notes.txt
learning rust
Rust 1.0 came out in 2015
rust has no null
```

## Requirements

**Use:** `minigrep [-i] [-n] <pattern> <file>`

1. Show, in the order of the file, each line that contains the pattern.
2. `-i` ignores the difference between upper and lower case, including accented letters.
3. `-n` puts the number of the line in front, starting from 1 and followed by `:`.
4. The options come before the pattern, in any order.
5. An option that doesn't exist, a missing pattern or file, too many arguments, or a file that can't be read are errors. The message goes to the error output and starts with `Error: `.
6. The exit code follows the real `grep`: 0 if it found something, 1 if it found nothing, and 2 if there was an error.

The search is in a function that knows nothing about the terminal or files:

```go
func Search(pattern, text string, ignoreCase bool) iter.Seq[Match]
```

## Where to start

1. Solve `Search` in [search.go](search.go), until its tests pass. If the iterator gets in the way, start with a function that returns a slice and convert it afterwards.
2. Write the options and the output in [main.go](main.go), until the other tests pass.

```bash
go test ./projects/03-mini-grep -run Search
go test ./projects/03-mini-grep
go run ./projects/03-mini-grep -n func projects/03-mini-grep/main.go
```

## Hints

<details>
<summary>Going through the lines</summary>

`strings.Lines(text)` is an iterator over the lines. Each one still has its `\n`, so remove it before you put it in the `Match`.

</details>

<details>
<summary>Ignoring case and keeping the original line</summary>

Compare with `strings.ToLower(line)`, but put the original `line` in the `Match`. The pattern only needs to be converted once, before the loop.

</details>

<details>
<summary>Reading the options</summary>

While the first argument starts with `-`, handle it with a `switch` and move on with `args = args[1:]`. The `flag` package would do most of this, but it chooses its own error messages.

</details>

<details>
<summary>Exit codes other than 0</summary>

`os.Exit(2)`, called only in `main`.

</details>

## Going further

- Accept several files, showing the name of each one before the line.
- `-v`, to show the lines that do **not** contain the pattern, and `-c`, to only count.
- Accept `-in` as `-i -n`, and `--` to end the options, so you can search for a text that starts with a hyphen.
- Read from the standard input when there is no file, so it works after a `|`.
- Read the file line by line with `bufio.Scanner`, without loading it whole. What changes in the signature of `Search`, and where do reading errors go?

The solution is in [solutions/projects/03-mini-grep](../../solutions/projects/03-mini-grep).
