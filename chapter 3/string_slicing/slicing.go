package main

import "fmt"

func main() {
	var s string = "Hello there"
	var b byte = s[6]
	x := s[7]

	fmt.Println(b)
	fmt.Println(x)

	var s2 string = s[4:7]
	var s3 string = s[:5]
	var s4 string = s[6:]

	fmt.Println(s2)
	fmt.Println(s3)
	fmt.Println(s4)

	var a string = "Hello 😊"
	var a2 string = a[4:7] // o �
	var a3 string = a[:5]
	var a4 string = a[6:]

	fmt.Println(a2)
	fmt.Println(a3)
	fmt.Println(a4)
	fmt.Println(len(a)) // this will give you 10, not 7 because sun emoji takes 4 bytes in UTF-8
}
