package main

import (
	"fmt"
	"slices"
)

// type Stack[T any] struct {
// 	vals []T
// }

type Stack[T comparable] struct {
	vals []T
}

func (s *Stack[T]) Push(val T) {
	s.vals = append(s.vals, val)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.vals) == 0 {
		var zero T
		return zero, false
	}
	top := s.vals[len(s.vals)-1]
	s.vals = s.vals[:len(s.vals)-1]
	return top, true
}

func (s Stack[T]) Contains(val T) bool {
	// for _, v := range s.vals {
	// 	if v == val {
	// 		return true
	// 	}
	// }
	// return false
	return slices.Contains(s.vals, val)
}

func main() {
	var intStack Stack[int]
	intStack.Push(10)
	intStack.Push(20)
	intStack.Push(30)

	v, ok := intStack.Pop()
	fmt.Println(v, ok)
	fmt.Println(intStack)

	var s Stack[int]
	s.Push(10)
	s.Push(20)
	s.Push(30)
	fmt.Println(s.Contains(10))
	fmt.Println(s.Contains(5))
	fmt.Println(s)
}
