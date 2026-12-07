package main

import "fmt"

func main() {
	type firstPerson struct {
		name string
		age  int
	}

	f := firstPerson{
		name: "Bob",
		age:  50,
	}

	var g struct {
		name string
		age  int
	}

	g = f               // you must equate them first
	fmt.Println(f == g) // for this to be true
}
