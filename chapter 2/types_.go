package main

import "fmt"

var x int = 10
var b byte = 100
var sum3 int = x + int(b)
var sum4 byte = byte(x) + b

func main() {
	fmt.Println(b)
	fmt.Println(sum3, sum4)
}
