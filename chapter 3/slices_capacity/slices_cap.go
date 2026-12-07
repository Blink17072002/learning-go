package main

import "fmt"

func main() {
	var x []int
	fmt.Println(x, len(x), cap(x)) // [] 0 0
	x = append(x, 10)
	fmt.Println(x, len(x), cap(x)) // [10] 1 1
	x = append(x, 20)
	fmt.Println(x, len(x), cap(x)) // [10 20] 2 2
	x = append(x, 30)
	fmt.Println(x, len(x), cap(x)) // [10 20 30] 3 4
	x = append(x, 40)
	fmt.Println(x, len(x), cap(x)) // [10 20 30 40] 4 4
	x = append(x, 50)
	fmt.Println(x, len(x), cap(x))

	y := make([]int, 5) // creates a slice with length and capacity of 5
	fmt.Println(y, len(y), cap(y))
	// never specify a capacity that is less than the length of a slice
	z := make([]int, 5, 10)
	z[2] = 2
	z[3] = 4
	fmt.Println(z, len(z), cap(z))
	clear(z)
	fmt.Println(z, len(z), cap(z))

	s := []string{"first", "second", "third"}
	fmt.Println(s, len(s))
	clear(s)
	fmt.Println(s, len(s))

	fmt.Println("New Update")
}
