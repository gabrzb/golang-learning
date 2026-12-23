package main

import (
	"errors"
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

func runProgram(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut strings.Builder
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "RUN_MAIN=1")
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			t.Fatal(err)
		}
	}
	return cmd.ProcessState.ExitCode(), out.String(), errOut.String()
}

func sample(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sample.txt")
	if err := os.WriteFile(path, []byte("Rust is fast\nlearning rust\nthe end\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOutput(t *testing.T) {
	file := sample(t)
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"rust", file}, 0, "learning rust\n"},
		{[]string{"-i", "-n", "RUST", file}, 0, "1:Rust is fast\n2:learning rust\n"},
		{[]string{"-n", "-i", "RUST", file}, 0, "1:Rust is fast\n2:learning rust\n"},
		{[]string{"java", file}, 1, ""},
	}
	for _, tt := range tests {
		code, stdout, stderr := runProgram(t, tt.args...)
		if code != tt.code || stdout != tt.want || stderr != "" {
			t.Errorf("%q: code %d, output %q, errors %q; want %d and %q", tt.args, code, stdout, stderr, tt.code, tt.want)
		}
	}
}

func TestErrorsExitWith2(t *testing.T) {
	file := sample(t)
	for _, args := range [][]string{
		{},
		{"rust"},
		{"-x", "rust", file},
		{"rust", file, "extra"},
		{"rust", filepath.Join(t.TempDir(), "missing")},
	} {
		code, stdout, stderr := runProgram(t, args...)
		if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "Error: ") {
			t.Errorf("%q: code %d, output %q, errors %q; want 2, nothing and \"Error: ...\"", args, code, stdout, stderr)
		}
	}
}
