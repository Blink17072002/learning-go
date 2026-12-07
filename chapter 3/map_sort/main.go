package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	scores := map[string]int{"Charlie": 85, "Alice": 95, "Bob": 90}

	// maps.Keys returns an iterator; slices.Sorted collects and sorts them
	for _, k := range slices.Sorted(maps.Keys(scores)) {
		fmt.Printf("%s: %d\n", k, scores[k])
	}
}
