package main

import (
	"errors"
	"fmt"
)

func doubleEven(i int) (int, error) {
	if i%2 != 0 {
		return 0, errors.New("only even numbers are processed")
	}
	return i * 2, nil
}

func doubleEven2(i int) (int, error) {
	if i%2 != 0 {
		return 0, fmt.Errorf("%d isn't an even number", i)
	}
	return i * 2, nil
}

func main() {
	result, err := doubleEven(5)

	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)

	result2, err2 := doubleEven(6)

	if err2 != nil {
		fmt.Println(err2)
	}
	fmt.Println(result2)

}
