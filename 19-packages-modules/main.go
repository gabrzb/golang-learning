// Import paths start with the module path from go.mod, followed by the folder.
package main

import (
	"fmt"

	"github.com/gabrzb/golang-learning/19-packages-modules/greet"
	"github.com/gabrzb/golang-learning/19-packages-modules/internal/textutil"
)

func main() {
	fmt.Println(greet.Hello("gopher"))
	fmt.Println(greet.Formal("Ada", "Lovelace"))
	fmt.Println("default greeting:", greet.DefaultGreeting)

	// greet.capitalize("x") would not compile: lowercase names stay inside their package.

	fmt.Println(textutil.Reverse("module"))
}
