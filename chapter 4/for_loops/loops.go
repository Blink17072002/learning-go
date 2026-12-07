package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	fmt.Println("-------------------------")

	j := 0
	for ; j < 10; j++ {
		fmt.Println(j)
	}

	fmt.Println("-------------------------")

	for k := 0; k < 10; {
		fmt.Println(k)
		if k%2 == 0 {
			k++
		} else {
			k += 2
		}
	}
}
