package main

import "fmt"

func failedUpdate(g *int) {
	x := 10
	g = &x
}

func main() {
	var f *int // nil - zero value of a pointer
	failedUpdate(f)
	fmt.Println(f) // nil
}
