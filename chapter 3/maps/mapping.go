package main

import "fmt"

func main() {
	var nilMap map[string]int // zero-value of a map is nil

	fmt.Println(nilMap)

	totalWins := map[string]int{}
	fmt.Println(totalWins)

	teams := map[string][]string{
		"Orcas":   {"Fred", "Ralph", "Bijou"},
		"Lions":   {"Sarah", "Peter", "Billie"},
		"Kittens": {"Waldo", "Raul", "Ze"},
	}

	fmt.Println(teams)
	fmt.Println(len(teams))

	ages := make(map[int][]string, 10)
	fmt.Println(ages)
	fmt.Println(len(ages))

}
