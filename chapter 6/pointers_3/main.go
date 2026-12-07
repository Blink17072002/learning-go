package main

import "fmt"

func main() {
	var x = new(int)
	var refX = &x
	fmt.Println(x == nil)
	fmt.Println(refX)
	fmt.Println(*x)
}
