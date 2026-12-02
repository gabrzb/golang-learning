package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	dir, err := os.MkdirTemp("", "io-files-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "notes.txt") // builds paths with the right separator for the OS

	// The simple way: write or read a whole file at once.
	if err := os.WriteFile(path, []byte("first line\n"), 0o644); err != nil {
		log.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ReadFile: %q\n", data)

	// Append with a buffered writer. Flush pushes the buffer to the file.
	if err := appendLines(path, "second line", "third line"); err != nil {
		log.Fatal(err)
	}

	// Read line by line, which works for files larger than memory.
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	n, err := countLines(f)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("lines:", n)

	// countLines accepts any io.Reader: a file, a string, a network connection.
	n, _ = countLines(strings.NewReader("a\nb\n"))
	fmt.Println("lines in string:", n)

	// io.Copy streams from a Reader to a Writer without loading everything.
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		log.Fatal(err)
	}
	if _, err := io.Copy(os.Stdout, f); err != nil {
		log.Fatal(err)
	}
}

func appendLines(path string, lines ...string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, line := range lines {
		fmt.Fprintln(w, line)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close() // Close reports write errors, so check it on files you write
}

func countLines(r io.Reader) (int, error) {
	scanner := bufio.NewScanner(r)
	count := 0
	for scanner.Scan() {
		count++
	}
	return count, scanner.Err()
}
