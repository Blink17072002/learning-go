package main

import (
	"fmt"
	"sort"
)

type Person struct {
	FirstName string
	LastName  string
	Age       int
}

func main() {

	people := []Person{
		{"Pat", "Patterson", 37},
		{"Tracy", "Bobdaughter", 23},
		{"Fred", "Fredson", 18},
	}

	fmt.Println(people)
	fmt.Println()

	sort.Slice(people, func(i, j int) bool {
		return people[i].LastName < people[j].LastName // arrange according to lastname alphabetical order (sort by last name)
	})
	fmt.Println(people)
	fmt.Println()

	sort.Slice(people, func(i, j int) bool {
		return people[i].Age < people[j].Age // arrange in ascending order of age (sort by age)
	})
	fmt.Println(people)
	fmt.Println()
}
