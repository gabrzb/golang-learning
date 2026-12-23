package main

import "fmt"

type Address struct {
	City    string
	Country string
}

type Person struct {
	Name    string
	Age     int
	Address // embedded: Person gets City and Country as its own fields
}

// Go has no constructors. A NewX function is the convention.
func NewPerson(name string, age int) Person {
	return Person{Name: name, Age: age}
}

func main() {
	// Name the fields in literals. Missing fields get zero values.
	p := Person{
		Name:    "Ana",
		Age:     30,
		Address: Address{City: "Porto", Country: "PT"},
	}
	fmt.Println(p.Name, p.Age)

	// Promoted fields from the embedded struct.
	fmt.Println(p.City, "is the same as", p.Address.City)

	// %+v prints field names.
	fmt.Printf("%+v\n", p)

	var zero Person
	fmt.Printf("zero value: %+v\n", zero)

	// Structs are values. Assignment copies them.
	q := p
	q.Name = "Bia"
	fmt.Println(p.Name, q.Name)

	// Structs with comparable fields support ==.
	fmt.Println("equal:", NewPerson("Ana", 30) == Person{Name: "Ana", Age: 30})

	// Anonymous structs work for one-off data, such as test cases.
	point := struct{ X, Y int }{1, 2}
	fmt.Println("point:", point)
}
