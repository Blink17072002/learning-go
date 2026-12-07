package main

import "fmt"

func main() {
	x := 10
	pointerToX := &x

	fmt.Println(pointerToX)
	fmt.Println(*pointerToX) // 10
	fmt.Println(*pointerToX == x)

	z := 5 + *pointerToX
	fmt.Println(z) // 15

	var y *int
	fmt.Println(y == nil)
	// fmt.Println(*y)
}
