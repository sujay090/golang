package main

import "fmt"

func main (){
	//dynamic array
	// uninitialized slice is nill
	// var nums []int
	// fmt.Println(nums) // []
	// fmt.Println(len(nums))

	var nums = make([]int,2,)
	fmt.Println(nums) // [0 0]
}