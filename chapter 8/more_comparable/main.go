package main

import "fmt"

type Thinger interface {
	Thing()
}

type ThingerInt int

func (t ThingerInt) Thing() {
	fmt.Println("ThingInt:", t)
}

type ThingerSlice []int

func (t ThingerSlice) Thing() {
	fmt.Println("ThingSlice:", t)
}

func Comparer[T comparable](t1, t2 T) {
	if t1 == t2 {
		fmt.Println("equal!")
	}
}

func main() {
	var a int = 10
	var b int = 10
	Comparer(a, b)

	var a2 ThingerInt = 20
	var b2 ThingerInt = 20
	Comparer(a2, b2)
	a2.Thing()

	// var a3 ThingerSlice = []int{1, 2, 3}
	// var b3 ThingerSlice = []int{1, 2, 3}
	// Comparer(a3, b3)
}
