package main

import "fmt"

func main() {
	var s string = "Hello, 😊"
	var bs []byte = []byte(s) // converts to utf-8 bytes
	var rs []rune = []rune(s) // converts to runes

	fmt.Println(bs) // [72 101 108 108 111 44 32 240 159 152 138]
	fmt.Print(rs)   // [72 101 108 108 111 44 32 128522]
}
