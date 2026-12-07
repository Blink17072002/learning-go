package main

import "fmt"

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

func MakePerson(firstName string, lastName string, age int) Person {
	return Person{
		FirstName: firstName,
		LastName:  lastName,
		Age:       age,
	}
}

func MakePersonPointer(firstName string, lastName string, age int) *Person {
	p := Person{
		FirstName: firstName,
		LastName:  lastName,
		Age:       age,
	}
	return &p
}

func main() {
	p1 := MakePerson("Ada", "Lovelace", 34)
	p2 := MakePersonPointer("Alan", "Turing", 35)
	fmt.Println(p1, p2)
}
