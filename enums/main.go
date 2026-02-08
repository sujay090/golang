package main

import "fmt"

// enums

const(
	received = "received"
	processing = "processing"
	shipped = "shipped"
	delivered = "delivered"
)




func chnageOrderStatus(staus string){
	fmt.Println("status updated to ", staus)
}





func main(){
 chnageOrderStatus("recived")
}