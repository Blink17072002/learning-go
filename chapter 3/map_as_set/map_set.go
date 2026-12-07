package main

import "fmt"

func main() {
	intSet := map[int]bool{}
	vals := []int{5, 10, 2, 5, 8, 7, 3, 9, 1, 2, 10}

	for _, v := range vals {
		intSet[v] = true
	}

	fmt.Println("intset:", intSet)
	fmt.Println("vals:", vals)

	fmt.Println(len(vals), len(intSet)) // len(vals) = 11, len(intSet) = 8 (no duplicate keys in a map)
	fmt.Println(intSet[5])
	fmt.Println(intSet[500])

	if intSet[100] {
		fmt.Println("100 is in the set")
	}
}
