// Command minigrep shows the lines of a file that contain a pattern.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	found, err := run(os.Args[1:], os.Stdout)
	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(2)
	case !found:
		os.Exit(1)
	}
}

func run(args []string, w io.Writer) (found bool, err error) {
	var ignoreCase, numbers bool
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "-i":
			ignoreCase = true
		case "-n":
			numbers = true
		default:
			return false, fmt.Errorf("unknown option %s", args[0])
		}
		args = args[1:]
	}
	if len(args) != 2 {
		return false, errors.New("use: minigrep [-i] [-n] <pattern> <file>")
	}
	text, err := os.ReadFile(args[1])
	if err != nil {
		return false, err
	}

	out := bufio.NewWriter(w)
	for match := range Search(args[0], string(text), ignoreCase) {
		found = true
		if numbers {
			fmt.Fprintf(out, "%d:", match.Number)
		}
		fmt.Fprintln(out, match.Line)
	}
	return found, out.Flush() // Flush reports any writing error from the loop
}
