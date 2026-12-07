package main

import "fmt"

func UpdateSlice(my_slice []string, val string) {
	my_slice[len(my_slice)-1] = val
	fmt.Println(my_slice)
}

func GrowSlice(my_slice []string, val string) {
	my_slice = append(my_slice, val)
	fmt.Println(my_slice)
}

func main() {
	the_slice := []string{"Bed", "Banana", "Berries", "Blue"}
	the_string := "Fruit"
	fmt.Println("the_slice_1", the_slice)
	UpdateSlice(the_slice, the_string)
	fmt.Println("the_slice_2", the_slice)
	GrowSlice(the_slice, the_string)
	fmt.Println("the_slice_3", the_slice)
}
