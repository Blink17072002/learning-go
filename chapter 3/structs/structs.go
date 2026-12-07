package main

import "fmt"

func main() {
	type person struct {
		name string
		age  int
		pet  string
	}

	var fred person
	bob := person{}

	fmt.Println(fred)
	fmt.Println(bob)

	julia := person{
		"Julia",
		40,
		"cat",
	}

	fmt.Println(julia)

	// A map-like struct literal
	// This style allows you to specify the fields in any order
	beth := person{
		age:  30,
		name: "Beth",
	}

	fmt.Println(beth)
	bob.name = "Bob"
	fmt.Println(bob.name)
}
