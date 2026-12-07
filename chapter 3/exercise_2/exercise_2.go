package main

import "fmt"

func main() {
	message := "Hi 🧑 and 👤"

	var rm []rune = []rune(message)

	fmt.Println(string(rm[3]))
}
