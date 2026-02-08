package main

import "fmt"

// numberd sequence of specific length

func main(){
	var nums [10]float32 
	// nums[0] = 1
	// nums[1] = 2
	// nums[2] = 3
	// nums[3] = 4
	// nums[4] = 5
	fmt.Println(len(nums)) // [0 0 0 0 0 0 0 0 0 0]
	fmt.Println(nums[0])
	fmt.Println(nums) // [1 2 3 4 5 0 0 0 0 0]

	var names [5]string
	names[0] = "abc"
	names[1] = "def"
	names[2] = "ghi"

	fmt.Println(names[0])
	fmt.Println(names) // [abc def ghi  0 0]
}