package main

import "fmt"

type PaymentProcessor interface {
	Pay(amount float64)
}

type BankTransfer struct{}
type CreditCard struct{}
type MobilePayment struct{}

func (b BankTransfer) Pay(amount float64) {
	fmt.Println("Processing payment using bank transfer")
}

func (c CreditCard) Pay(amount float64) {
	fmt.Println("Processing payment using credit card")
}

func (m MobilePayment) Pay(amount float64) {
	fmt.Println("Processing payment using mobile")
}

func ProcessPayment(p PaymentProcessor, amount float64) {
	p.Pay(amount)
}

func main() {
	bank := BankTransfer{}
	credit := CreditCard{}
	mobile := MobilePayment{}

	ProcessPayment(bank, 200)
	ProcessPayment(credit, 150)
	ProcessPayment(mobile, 100)
}
