package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	deferOrder()
	fmt.Println("deferArgs:", deferArgs())
	fmt.Println("doubled on return:", doubleOnReturn())

	if err := writeFile(os.TempDir() + "/defer-demo.txt"); err != nil {
		fmt.Println("write error:", err)
	}

	q, err := safeDivide(10, 0)
	fmt.Println("safeDivide(10, 0):", q, err)

	q, err = safeDivide(10, 2)
	fmt.Println("safeDivide(10, 2):", q, err)
}

// Deferred calls run when the function returns, last in first out.
func deferOrder() {
	for i := range 3 {
		defer fmt.Println("deferred", i)
	}
	fmt.Println("body done")
}

// Go evaluates the arguments of a deferred call at the defer line, not at return.
func deferArgs() int {
	x := 1
	defer fmt.Println("deferred sees x =", x) // prints 1
	x = 2
	return x
}

// A deferred closure can read and change named results after return sets them.
func doubleOnReturn() (n int) {
	defer func() { n *= 2 }()
	return 21
}

// The common use: release a resource right after acquiring it.
func writeFile(path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	// Close can fail on write, so keep its error if nothing else went wrong.
	defer func() { err = errors.Join(err, f.Close()) }()

	_, err = f.WriteString("hello\n")
	return err
}

// recover stops a panic, but only inside a deferred function.
// Use it at boundaries (a request handler, a worker) to turn a crash into an error.
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered: %v", r)
		}
	}()
	return a / b, nil // integer division by zero panics
}
