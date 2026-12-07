package main

import "fmt"

func main() {
	samples := []string{"hello", "apple_π!"}

outer: //  labels are indented to the same level as surrounding function
	for _, sample := range samples {
		for i, r := range sample {
			fmt.Println(i, r, string(r))
			if r == 'l' {
				continue outer
			}
		}
		fmt.Println()
	}
}
