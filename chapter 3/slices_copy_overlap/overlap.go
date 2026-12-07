package main

import "fmt"

func main() {
	x := []int{1, 2, 3, 4}
	fmt.Println(x[:3])
	fmt.Println(x[1:])
	num := copy(x[:3], x[1:])
	fmt.Println(x)
	fmt.Println(num)

	fmt.Println("-------------------------")
	fmt.Print("\n")

	// Taking the slice of an array
	a := []int{1, 2, 3, 4}
	b := [4]int{5, 6, 7, 8}
	c := make([]int, 2)
	copy(c, b[:])
	fmt.Println(c) // [5, 6]
	copy(b[:], a)
	fmt.Println(b) // [1, 2, 3, 4]
}
