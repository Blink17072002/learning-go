package main

import "fmt"

func main() {
	f := func(j int) {
		fmt.Println("printing", j, "from inside of an anonymous function")
	}
	for i := range 5 {
		f(i)
	}
	fmt.Println()

	// Another way to write the above code
	for i := range 3 {
		func(j int) {
			fmt.Println("printing", j, "from inside of an anoymous function")
		}(i)
	}
}
