# Project: task manager

A command-line program that keeps a to-do list in a text file. It brings together stages 1 to 8: a slice of structs for the tasks, a `switch` for the commands, errors as values and a file to store everything.

```text
$ tasks add buy milk
Added: buy milk
$ tasks add call Ana
Added: call Ana
$ tasks done 1
Done: buy milk
$ tasks list
1. [x] buy milk
2. [ ] call Ana
$ tasks remove 7
Error: there is no task 7
```

During development, call it through `go run`:

```bash
go run ./projects/02-task-manager add buy milk
```

## Requirements

**Commands**

1. `add <text>` creates a task at the end of the list. The text may have several words.
2. `list` shows the tasks numbered from 1, or `No tasks.`.
3. `done <number>` marks a task as finished.
4. `remove <number>` deletes a task, and the following ones move up.

**File**

5. The tasks go to `tasks.txt` in the current folder. If the `TASKS_FILE` environment variable exists, its value is used as the path. The tests depend on this.
6. Each line is a task: `[ ] buy milk` or `[x] buy milk`.
7. A file that doesn't exist is an empty list, not an error.

**Errors**

8. Every error goes to the error output, starting with `Error: `, and the program exits with code 1. It never panics.
9. These are errors: a missing or unknown command, `add` without text or with a line break in it, a number that is invalid or that no task has, a line in the file that doesn't follow the format, and any failure to read or write.
10. When there is an error, the file stays as it was.

## Where to start

The project comes with an empty `main` and complete tests, which run your program from the outside. The internal organization is up to you.

```bash
go test ./projects/02-task-manager
go test ./projects/02-task-manager -run Add   # only the tests with "Add" in the name
```

One order that works:

1. A `Task` struct and the `add` and `list` commands, saving to the file.
2. `done` and `remove`.
3. The error cases, one test at a time.
4. A second file for reading and writing, once `main.go` starts to get long.

## Hints

<details>
<summary>Reading the arguments</summary>

`os.Args[1:]` has the arguments without the program's own name. `strings.Join(args[1:], " ")` puts the text of the task back together.

</details>

<details>
<summary>Exiting with code 1</summary>

Leave all the work to a function that returns an error, and let `main` only show the outcome:

```go
func main() {
	message, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Println(message)
}
```

`os.Exit` ends the program without running the deferred calls, which is one more reason to call it only here.

</details>

<details>
<summary>Telling a missing file from another failure</summary>

`errors.Is(err, fs.ErrNotExist)`. The [Errors](../../stages/06-errors/01-errors.md) note explains `errors.Is`.

</details>

<details>
<summary>Reading each line of the file</summary>

`strings.CutPrefix(line, "[x] ")` returns the rest of the text and whether the line starts that way.

</details>

<details>
<summary>The wrong task appears in "Removed"</summary>

`slices.Delete` moves the following items back in the same memory. Keep the text of the task before you call it.

</details>

## Going further

- `list --pending`, to show only the unfinished ones.
- Saving to a temporary file and then renaming it, so a power cut in the middle of the write doesn't lose the list.
- Priorities or due dates. How do you keep reading the old files?

The solution is in [solutions/projects/02-task-manager](../../solutions/projects/02-task-manager).
