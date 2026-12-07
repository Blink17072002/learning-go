package main

func main() {
	type person struct {
		FirstName  string
		MiddleName *string
		LastName   string
	}

	p := person{
		FirstName:  "Pat",
		MiddleName: "Perry", // this won't compile
		LastName:   "Peterson",
	}
}
