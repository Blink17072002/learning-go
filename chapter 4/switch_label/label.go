package main

import "fmt"

func main() {
	for i := 0; i < 10; i++ {
		switch i {
		case 0, 2, 4, 6:
			fmt.Println(i, "is even")
		case 3:
			fmt.Println(i, "is divisible by 3 but not 2")
		case 7:
			fmt.Println("exit the loop!")
			break
		default:
			fmt.Println(i, "is boring")
		}
	}

	fmt.Println()

loop:
	for j := 0; j < 10; j++ {
		switch j {
		case 0, 2, 4, 6:
			fmt.Println(j, "is even")
		case 3:
			fmt.Println(j, "is divisible by 3 but not 2")
		case 7:
			fmt.Println("exit the loop!")
			break loop
		default:
			fmt.Println(j, "is boring")
		}
	}
}
