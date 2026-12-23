// Package files has the exercises of stage 8.
package files

import "io"

// Exercise 1: count the words that r delivers. bufio.ScanWords helps. Return
// the reading error, if there is one.
func CountWords(r io.Reader) (int, error) {
	// TODO: write your solution.
	return 0, nil
}

// Exercise 2: copy r to w with a number in front of each line: "1: first".
// Every line written ends with a line break.
func NumberLines(w io.Writer, r io.Reader) error {
	// TODO: write your solution.
	return nil
}

// Exercise 3: write the lines to the file at path, replacing what was there,
// each one followed by a line break.
func SaveLines(path string, lines []string) error {
	// TODO: write your solution.
	return nil
}

// Config is what DecodeConfig reads.
//
// Exercise 4: add the struct tags for the keys "host", "port" and "debug".
// "debug" is left out of the JSON when it is false.
type Config struct {
	Host  string
	Port  int
	Debug bool
}

// DecodeConfig reads the JSON. An unknown key is an error, and a missing port
// is 8080.
func DecodeConfig(data []byte) (Config, error) {
	// TODO: write your solution.
	return Config{}, nil
}
