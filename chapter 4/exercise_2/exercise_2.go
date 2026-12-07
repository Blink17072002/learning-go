package main

import (
	"fmt"
	"math/rand"
)

func main() {
	x := []int{}
	for len(x) < 100 {
		random_num := rand.Intn(100)
		x = append(x, random_num)
	}
	fmt.Println(x)
	for _, num := range x {
		switch {
		case num%2 == 0:
			fmt.Println("Two")
		case num%3 == 0:
			fmt.Println("Three")
		case num%2 == 0 && num%3 == 0:
			fmt.Println("Six")
		default:
			fmt.Println("Never mind")
		}
	}
}
