package main

import "fmt"

func main() {
	i := 1
	for i < 100 {
		fmt.Println(i)
		i = i * 2
	}

	fmt.Println("----------------------------")

	for j := 1; j < 100; j = j * 2 {
		fmt.Println(j)
	}
}
