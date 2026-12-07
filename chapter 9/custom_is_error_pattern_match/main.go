package main

import (
	"fmt"
	"slices"
)

type MyErr struct {
	Codes []int
}

type ResourceErr struct {
	Resource string
	Code     int
}

// type error interface {
// 	Error() string
// }

func (me MyErr) Error() string {
	return fmt.Sprintf("codes: %v", me.Codes)
}

func (me MyErr) Is(target error) bool {
	if me2, ok := target.(MyErr); ok {
		return slices.Equal(me.Codes, me2.Codes)
	}
	return false
}

func (re ResourceErr) Error() string {
	return fmt.Sprintf("%s: %d", re.Resource, re.Code)
}

func (re ResourceErr) Is(target error) bool {
	if other, ok := target.(ResourceErr); ok {
		ignoreResource := other.Resource == ""
		ignoreCode := other.Code == 0
		matchResource := other.Resource == re.Resource
		matchCode := other.Code == re.Code

		return matchResource && matchCode ||
			matchResource && ignoreCode ||
			ignoreResource && matchCode
	}
	return false
}

// func main() {
// 	test := MyErr{
// 		Codes: []int{1, 3, 4, 5},
// 	}
// 	err_test := test.Error()
// 	err_is_test := test.Is(errors.New("Just Testing"))

// 	fmt.Println(err_test)
// 	fmt.Println(err_is_test)
// }
