package main

import "fmt"

func main() {
	evenVals := []int{2, 4, 6, 8, 10}
	for i, v := range evenVals {
		if i == 0 {
			continue
		}
		if i == len(evenVals)-1 {
			break
		}
		fmt.Println(i, v)
	}

	fmt.Println("\n--------------------------------")

	evenVals2 := []int{2, 4, 6, 8, 10}
	for i := 1; i < len(evenVals2)-1; i++ {
		fmt.Println(i, evenVals2[i])
	}

	fmt.Println("\n--------------------------------")

	// This is illegal
	// evenVals3 := []int{2, 4, 6, 8, 10}
	// for i = 1, v := range len(evenVals3) - 1 {
	// 	if i == 0 {
	// 		continue
	// 	}
	// 	fmt.Println(i, v)
	// }
}
