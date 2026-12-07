package main

import "fmt"

type GenericInterface interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

func GenericFunc[T GenericInterface](val T) T {
	return val * 2
}

func main() {
	var a int = 20
	fmt.Println(GenericFunc(a))
}
