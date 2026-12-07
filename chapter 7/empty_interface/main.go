package main

import "fmt"

var i any

// var i interface{}

func main() {
	i = 20
	i = "hello"
	i = struct {
		FirstName string
		LastName  string
	}{"Fred", "Fredson"}

	fmt.Println(i)
}
