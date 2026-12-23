package main

import "fmt"

type User struct {
	Name  string
	Score int
}

func main() {
	// &x gives the address of x. *p reads or writes the value at that address.
	x := 10
	p := &x
	*p = 20
	fmt.Println("x:", x, "p points to:", *p)

	// Arguments are copied. Pass a pointer to let the function change the caller's value.
	n := 1
	incrementCopy(n)
	fmt.Println("after incrementCopy:", n) // 1
	increment(&n)
	fmt.Println("after increment:", n) // 2

	// Go dereferences struct pointers for you: u.Score means (*u).Score.
	u := &User{Name: "Ana"}
	addPoints(u, 5)
	fmt.Printf("%+v\n", *u)

	// new(T) allocates a zero T and returns *T.
	count := new(int)
	*count++
	fmt.Println("count:", *count)

	// The zero value of a pointer is nil. Dereferencing nil panics, so check first.
	var missing *User
	fmt.Println("missing is nil:", missing == nil)
	fmt.Println("name:", nameOf(missing))

	// Returning a pointer to a local variable is safe. Go keeps it alive as long as it is used.
	fresh := newUser("Bia")
	fmt.Println(fresh.Name)
}

func incrementCopy(n int) { n++ }

func increment(n *int) { *n++ }

func addPoints(u *User, points int) { u.Score += points }

func nameOf(u *User) string {
	if u == nil {
		return "<nobody>"
	}
	return u.Name
}

func newUser(name string) *User {
	u := User{Name: name}
	return &u
}
