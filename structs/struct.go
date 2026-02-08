package main

import (
	"fmt"
	"time"
)

// order struct

type Order struct{
	id string
	amount float32
	status string
	createdAt time.Time // nanosec presison
}

func (o *Order) chnageStatus (status string){
	o.status = status
}


func main(){

	order:= Order{
		id: "123",
		amount: 12.34,
		status: "pending",
		createdAt: time.Now(),
	}

	fmt.Println("Order struct", order)
}
