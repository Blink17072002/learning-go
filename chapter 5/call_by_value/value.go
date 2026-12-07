package main

import "fmt"

type person struct {
	age  int
	name string
}

func modifyFails(i int, s string, p person) (int, string, string) {
	i = i * 2
	s = "Goodbye"
	p.name = "Bob"
	return i, s, p.name
}

func main() {
	p := person{}
	i := 2
	s := "Hello"
	fmt.Println(modifyFails(i, s, p))
	fmt.Println(i, s, p)
}
