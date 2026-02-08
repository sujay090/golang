package main

import "fmt"

func main() {
	nums := []int{2, 7, 11, 15}
	sum := 0

	for _, num := range nums {
		sum = sum + num
	}
	fmt.Println(sum)


	m := map[string]string{"name":"sujay pradhna ","age":"22"}

	for k,v :=range m{
		fmt.Println(k,v)
	}
}
