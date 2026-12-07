package main

import "fmt"

func main() {
	a := 20
	f := func() {
		fmt.Println(a)
		a = 30
	}
	f()
	fmt.Println(a)
	fmt.Println()

	// Shadowing a variable inside a closure
	b := 20
	g := func() {
		fmt.Println(b)
		b := 30
		fmt.Println(b)
	}
	g()
	fmt.Println(b)
}
