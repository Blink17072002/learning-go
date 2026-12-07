package main

import "fmt"

type MyInt int

func main() {
	var i any
	var mine MyInt = 20
	i = mine
	i2 := i.(MyInt)
	// i3 := mine.(MyInt)
	// i4 := i.(int)
	// fmt.Println(i4) // panics at runtime
	// i5, ok := i.(int)
	// if !ok {
	// 	return fmt.Errorf("Unexpected type for %v", i)
	// }
	fmt.Println(i2 + 1)
}
