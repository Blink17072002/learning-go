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
}
