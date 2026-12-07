package main

import (
	"fmt"
	"strconv"
)

func add(i int, j int) int { return i + j }
func sub(i int, j int) int { return i - j }
func mul(i int, j int) int { return i * j }
func div(i int, j int) int { return i / j }

var opMap = map[string]func(int, int) int{
	"+": add,
	"-": sub,
	"*": mul,
	"/": div,
}

func main() {
	expressions := [][]string{
		{"2", "+", "3"},
		{"2", "-", "3"},
		{"2", "*", "3"},
		{"2", "/", "3"},
		{"2", "%", "3"},
		{"two", "+", "three"},
		{"5"},
	}

	for _, expression := range expressions {
		if len(expression) != 3 {
			fmt.Println("invalid expression:", expression)
			continue
		}

		p1, err := strconv.Atoi(expression[0])
		// fmt.Println("p1:", p1)
		// fmt.Println("err:", err)
		// fmt.Println()

		if err != nil {
			fmt.Println(err)
			continue
		}

		op := expression[1]
		// fmt.Println("op:", op)
		// fmt.Println()

		opFunc, ok := opMap[op]
		// fmt.Println("ok:", ok)

		// fmt.Println()

		if !ok {
			fmt.Println("unsupported operator:", op)
			continue
		}

		p2, err := strconv.Atoi(expression[2])
		// fmt.Println("p2:", p2)
		// fmt.Println("err:", err)
		// fmt.Println()

		if err != nil {
			fmt.Println(err)
			continue
		}

		result := opFunc(p1, p2)
		fmt.Println(result)
	}
}
