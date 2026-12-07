package main

import "fmt"

func main() {
	type Employee struct {
		firstName string
		lastName  string
		id        int
	}

	bob := Employee{
		id: 1,
	}

	shade := Employee{
		firstName: "shade",
		lastName:  "fola",
		id:        3,
	}

	var tunde Employee

	tunde.firstName = "Tunde"
	tunde.lastName = "Oyediran"
	tunde.id = 3

	fmt.Println(bob)
	fmt.Println(shade)
	fmt.Println(tunde)
}
