package main

import "fmt"

func main() {
	var x [3]int                             // [0, 0, 0]
	var y = [3]int{10, 20, 30}               // [10, 20, 30]
	var z = [12]int{1, 5: 4, 6, 10: 100, 15} // [1 0 0 0 0 4 6 0 0 0 100 15]
	var a = [...]int{1, 3, 4, 6, 7}          // [1 3 4 6 7]

	x[0] = 10
	fmt.Println(x)
	fmt.Println(y)
	fmt.Println(z)
	fmt.Println(a)
	fmt.Println(len(z))
}
