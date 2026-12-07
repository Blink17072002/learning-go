package main

import "fmt"

func main() {
	var x int32 = 10
	var y bool = true
	var a bool = false
	pointerX := &x
	pointerY := &y
	pointerA := &a
	var pointerZ *string

	fmt.Println(pointerX)
	fmt.Println(pointerY)
	fmt.Println(pointerA)
	fmt.Println(pointerZ)
}
