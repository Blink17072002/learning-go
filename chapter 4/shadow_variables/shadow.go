package main

import "fmt"

func main() {
	x := 10 // shadowed variable
	if x > 5 {
		fmt.Println(x)
		x := 5 // shadowing variable - declaring a variable with the same name
		fmt.Println(x)
	}
	fmt.Println(x)
}
