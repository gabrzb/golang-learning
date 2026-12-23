package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

type Task struct {
	Text string
	Done bool
}

// String is the format of a line in the file, also used by list.
func (t Task) String() string {
	if t.Done {
		return "[x] " + t.Text
	}
	return "[ ] " + t.Text
}

func parseTask(line string) (Task, bool) {
	if text, ok := strings.CutPrefix(line, "[ ] "); ok {
		return Task{Text: text}, true
	}
	text, ok := strings.CutPrefix(line, "[x] ")
	return Task{Text: text, Done: true}, ok
}

// load reads the tasks. A file that doesn't exist is an empty list.
func load(path string) ([]Task, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tasks []Task
	number := 0
	for line := range strings.Lines(string(data)) {
		number++
		task, ok := parseTask(strings.TrimRight(line, "\r\n"))
		if !ok {
			return nil, fmt.Errorf("%s: line %d isn't a task", path, number)
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func save(path string, tasks []Task) error {
	var text strings.Builder
	for _, task := range tasks {
		fmt.Fprintln(&text, task)
	}
	return os.WriteFile(path, []byte(text.String()), 0o644)
}
