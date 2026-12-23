package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The tests run your program from the outside, as a user would. To do that,
// the test binary starts itself again with RUN_MAIN set, which calls main.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_MAIN") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

// cli keeps an isolated tasks file for each test.
type cli struct {
	t    *testing.T
	file string
}

func newCLI(t *testing.T, content string) cli {
	c := cli{t, filepath.Join(t.TempDir(), "tasks.txt")}
	if content != "" {
		if err := os.WriteFile(c.file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func (c cli) run(args ...string) (code int, stdout, stderr string) {
	c.t.Helper()
	var out, errOut strings.Builder
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "RUN_MAIN=1", "TASKS_FILE="+c.file)
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			c.t.Fatal(err)
		}
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func (c cli) ok(want string, args ...string) {
	c.t.Helper()
	code, stdout, stderr := c.run(args...)
	if code != 0 {
		c.t.Fatalf("%q exited with %d: %s", args, code, stderr)
	}
	if got := strings.TrimSpace(stdout); got != want {
		c.t.Errorf("%q printed %q; want %q", args, got, want)
	}
}

func (c cli) fails(args ...string) {
	c.t.Helper()
	code, _, stderr := c.run(args...)
	if code != 1 || !strings.HasPrefix(stderr, "Error: ") {
		c.t.Errorf("%q exited with %d and %q; want 1 and \"Error: ...\"", args, code, stderr)
	}
}

func (c cli) contains(want string) {
	c.t.Helper()
	got, err := os.ReadFile(c.file)
	if err != nil {
		c.t.Fatal(err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(want) {
		c.t.Errorf("file = %q; want %q", got, want)
	}
}

func TestListWithoutAFile(t *testing.T) {
	newCLI(t, "").ok("No tasks.", "list")
}

func TestAddSavesToTheFile(t *testing.T) {
	c := newCLI(t, "")
	c.ok("Added: buy milk", "add", "buy", "milk")
	c.ok("Added: call Ana", "add", "call Ana")
	c.contains("[ ] buy milk\n[ ] call Ana")
	c.ok("1. [ ] buy milk\n2. [ ] call Ana", "list")
}

func TestDoneMarksOnlyOne(t *testing.T) {
	c := newCLI(t, "[ ] a\n[ ] b\n")
	c.ok("Done: b", "done", "2")
	c.ok("1. [ ] a\n2. [x] b", "list")
}

func TestRemoveRenumbers(t *testing.T) {
	c := newCLI(t, "[ ] a\n[x] b\n[ ] c\n")
	c.ok("Removed: a", "remove", "1")
	c.ok("1. [x] b\n2. [ ] c", "list")
}

func TestRemovingTheLastOneLeavesAnEmptyList(t *testing.T) {
	c := newCLI(t, "[ ] a\n")
	c.ok("Removed: a", "remove", "1")
	c.ok("No tasks.", "list")
}

func TestInvalidCommands(t *testing.T) {
	c := newCLI(t, "")
	c.fails()
	c.fails("fly")
	c.fails("add")
	c.fails("add", "  ")
	c.fails("add", "two\nlines")
	if _, err := os.Stat(c.file); !errors.Is(err, fs.ErrNotExist) {
		t.Error("an invalid command created the file")
	}
}

func TestInvalidNumbersChangeNothing(t *testing.T) {
	const content = "[ ] a\n[ ] b\n"
	c := newCLI(t, content)
	for _, command := range []string{"done", "remove"} {
		c.fails(command)
		for _, number := range []string{"0", "3", "-1", "x"} {
			c.fails(command, number)
		}
	}
	c.contains(content)
}

func TestCorruptedFileIsPreserved(t *testing.T) {
	const content = "[ ] a\nsomething else\n"
	c := newCLI(t, content)
	c.fails("list")
	c.fails("add", "b")
	c.contains(content)
}

func TestUnreadableFile(t *testing.T) {
	c := newCLI(t, "")
	// A folder in place of the file makes reading fail.
	if err := os.Mkdir(c.file, 0o755); err != nil {
		t.Fatal(err)
	}
	c.fails("list")
}
