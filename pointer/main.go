package main

import "fmt"

func chnageNum(num *int){
	*num = 100
	fmt.Println("In chnages num",*num)
}

func main(){
	num:=1
	chnageNum(&num)
	fmt.Println("In main num", num)
}