package main

import "fmt"

func makePointer[T any](t T) *T {
	return &t
}

func main() {
	type person struct {
		FirstName  string
		MiddleName *string
		LastName   string
	}

	p := person{
		FirstName:  "Pat",
		MiddleName: new("Perry"),
		LastName:   "Peterson",
	}

	c := person{
		FirstName:  "Cheryl",
		MiddleName: makePointer("Charis"),
		LastName:   "Chardona",
	}

	fmt.Println(p)
	fmt.Println(c)
}
