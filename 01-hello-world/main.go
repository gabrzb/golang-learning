// Every runnable Go program has a package main with a func main.
package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")

	name := "Gopher"
	fmt.Printf("Hello, %s! Your name has %d letters.\n", name, len(name))

	msg := fmt.Sprintf("%v and %v", "Go", 2009)
	fmt.Println(msg)
}
