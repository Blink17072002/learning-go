package main

import "fmt"

func main() {
	var greetings = []string{"Hello", "Hola", "नमस्कार", "こんにちは", "Привіт"}
	sub1 := greetings[:2]
	sub2 := greetings[1:4]
	sub3 := greetings[3:]
	fmt.Println("greetings", greetings)
	fmt.Println("sub1:", sub1)
	fmt.Println("sub2:", sub2)
	fmt.Println("sub3:", sub3)
}
