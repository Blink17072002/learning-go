package main

import (
	"fmt"
	"maps"
)

func main() {
	m := map[string]int{
		"hello": 5,
		"world": 10,
	}
	fmt.Println(m)
	delete(m, "hello")
	fmt.Println(m)

	// Emptying a map
	m = map[string]int{
		"hello": 5,
		"world": 10,
	}
	fmt.Println(m, len(m))
	clear(m)
	fmt.Println(m, len(m))

	// Comparing maps: maps.Equal
	m = map[string]int{
		"hello": 5,
		"world": 10,
	}

	n := map[string]int{
		"hello": 5,
		"world": 10,
	}
	fmt.Println(maps.Equal(m, n))
}
