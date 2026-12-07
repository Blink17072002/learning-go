package main

import "fmt"

type Employee struct {
	Name string
	ID   string
}

func (e Employee) Description() string {
	return fmt.Sprintf("%s (%s)", e.Name, e.ID)
}

type Manager struct {
	Employee // embedded - because it has no name assigned to it
	Reports  []Employee
}

// func(m Manager)FindNewEmployees() []Employee{

// }

func main() {
	m := Manager{
		Employee: Employee{
			Name: "Bob Bobson",
			ID:   "12345",
		},
		Reports: []Employee{},
	}

	fmt.Println(m.Employee.ID)
	fmt.Println(m.ID)
	fmt.Println(m.Reports)
	fmt.Println(m.Description())
}
