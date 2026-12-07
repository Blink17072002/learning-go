package main

import "fmt"

type Printable interface {
	fmt.Stringer
	~int | ~float64
}

type MyInt int

type MyFloat float64

func (rec MyInt) String() string {
	return fmt.Sprint(int(rec))
}

func (rec MyFloat) String() string {
	return fmt.Sprint(float64(rec))
}

func MyPrinter[P Printable](param P) {
	fmt.Println(param)
}

func main() {
	a := MyInt(10)
	b := MyFloat(30.345)

	MyPrinter(a)
	MyPrinter(b)
}
