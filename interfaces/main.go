package main

import "fmt"

type payment struct{}

func (p *payment) pay(amount float32) {
	razorPayPayment:= razorPay{}
	razorPayPayment.pay(amount)
}


type razorPay struct {

}

func (r razorPay) pay(amount float32) {
	fmt.Println("paying using razorpay",amount)
}

func main(){
	newPayment := payment{}
	newPayment.pay(100)
}
