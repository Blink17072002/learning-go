package main

import "fmt"

func main() {
	xArray := [4]int{5, 6, 7, 8}
	xSlice := xArray[:]

	fmt.Println(xArray)
	fmt.Println(xSlice)

	x := [4]int{5, 6, 7, 8}
	y := x[:2]
	z := x[2:]
	x[0] = 10

	fmt.Println("x:", x)
	fmt.Println("y", y)
	fmt.Println("z", z)
}
