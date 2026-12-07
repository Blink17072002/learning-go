package main

import "fmt"

func prefixer(word string) func(string) string {
	return func(input string) string {
		return word + " " + input
	}
}

func main() {
	helloPrefix := prefixer("Hello")
	fmt.Println(helloPrefix("Bob"))   // should print Hello Bob
	fmt.Println(helloPrefix("Maria")) // should print Hello Maria
}
