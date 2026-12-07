package main

import (
	"fmt"
	"slices"
)

func main() {
	// Using [...] makes an array. Using [] makes a slice
	var x = []int{10, 20, 30} // [10 20 30]
	fmt.Println(x)
	var y = []int{1, 5: 4, 6, 10: 100, 15} // [1 0 0 0 0 4 6 0 0 0 100 15]
	fmt.Println(y)
	var z [][]int  // - a slice of slices
	fmt.Println(z) // []
	var a []int
	fmt.Println(a) // []

	b := []int{1, 2, 3, 4, 5}
	c := []int{1, 2, 3, 4, 5}
	d := []int{1, 2, 3, 4, 5, 6}
	// s := []string{"a", "b", "c"}
	fmt.Println(slices.Equal(b, c)) // true
	fmt.Println(slices.Equal(b, d)) // false
	// fmt.Println(slices.Equal(b, s)) // does not compile

	var e []int
	e = append(e, 10)
	fmt.Println(e)
	e = append(e, 4, 5, 6) // you can append more than one value at a time
	fmt.Println(e)
	// f = append(f, 1, 2) // this will not compile
}
