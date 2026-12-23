// Command tasks keeps a to-do list in a text file.
package main

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	message, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
	fmt.Println(message)
}

func run(args []string) (string, error) {
	if len(args) == 0 {
		return "", errors.New("missing command: use add, list, done or remove")
	}
	path := cmp.Or(os.Getenv("TASKS_FILE"), "tasks.txt")
	command, rest := args[0], args[1:]

	switch command {
	case "add":
		return add(path, strings.TrimSpace(strings.Join(rest, " ")))
	case "list":
		return list(path)
	case "done":
		return done(path, rest)
	case "remove":
		return remove(path, rest)
	default:
		return "", fmt.Errorf("unknown command %q", command)
	}
}

func add(path, text string) (string, error) {
	if text == "" {
		return "", errors.New("the task has no text")
	}
	if strings.ContainsAny(text, "\r\n") {
		return "", errors.New("the text can't have a line break")
	}
	tasks, err := load(path)
	if err != nil {
		return "", err
	}
	return "Added: " + text, save(path, append(tasks, Task{Text: text}))
}

func list(path string) (string, error) {
	tasks, err := load(path)
	if err != nil {
		return "", err
	}
	if len(tasks) == 0 {
		return "No tasks.", nil
	}
	lines := make([]string, len(tasks))
	for i, task := range tasks {
		lines[i] = fmt.Sprintf("%d. %v", i+1, task)
	}
	return strings.Join(lines, "\n"), nil
}

func done(path string, args []string) (string, error) {
	tasks, i, err := find(path, args)
	if err != nil {
		return "", err
	}
	tasks[i].Done = true
	return "Done: " + tasks[i].Text, save(path, tasks)
}

func remove(path string, args []string) (string, error) {
	tasks, i, err := find(path, args)
	if err != nil {
		return "", err
	}
	text := tasks[i].Text // Delete moves the following tasks over this one
	return "Removed: " + text, save(path, slices.Delete(tasks, i, i+1))
}

// find loads the tasks and turns the number the user typed into an index.
func find(path string, args []string) ([]Task, int, error) {
	if len(args) != 1 {
		return nil, 0, errors.New("give the number of one task")
	}
	number, err := strconv.Atoi(args[0])
	if err != nil {
		return nil, 0, fmt.Errorf("%q isn't a number", args[0])
	}
	tasks, err := load(path)
	if err != nil {
		return nil, 0, err
	}
	if number < 1 || number > len(tasks) {
		return nil, 0, fmt.Errorf("there is no task %d", number)
	}
	return tasks, number - 1, nil
}
