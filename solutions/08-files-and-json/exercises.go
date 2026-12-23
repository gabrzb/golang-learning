// Package files has the exercises of stage 8.
package files

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// Exercise 1: count the words that r delivers. bufio.ScanWords helps. Return
// the reading error, if there is one.
func CountWords(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	scanner.Split(bufio.ScanWords)
	count := 0
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}

// Exercise 2: copy r to w with a number in front of each line: "1: first".
// Every line written ends with a line break.
func NumberLines(w io.Writer, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for number := 1; scanner.Scan(); number++ {
		if _, err := fmt.Fprintf(w, "%d: %s\n", number, scanner.Text()); err != nil {
			return err
		}
	}
	return scanner.Err()
}

// Exercise 3: write the lines to the file at path, replacing what was there,
// each one followed by a line break.
func SaveLines(path string, lines []string) error {
	var text strings.Builder
	for _, line := range lines {
		text.WriteString(line + "\n")
	}
	return os.WriteFile(path, []byte(text.String()), 0o644)
}

// Config is what DecodeConfig reads.
//
// Exercise 4: add the struct tags for the keys "host", "port" and "debug".
// "debug" is left out of the JSON when it is false.
type Config struct {
	Host  string `json:"host"`
	Port  int    `json:"port"`
	Debug bool   `json:"debug,omitempty"`
}

// DecodeConfig reads the JSON. An unknown key is an error, and a missing port
// is 8080.
func DecodeConfig(data []byte) (Config, error) {
	config := Config{Port: 8080}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&config); err != nil {
		return Config{}, fmt.Errorf("decode config: %w", err)
	}
	return config, nil
}
